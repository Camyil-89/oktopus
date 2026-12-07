-- Синхронизируйте с web/assets/inspect/luaExamples.ts (any-file-upload-heuristic).
local MIN_MEDIA_BYTES = 2048

local function is_plausible_filename(s)
  return type(s) == "string"
    and s ~= ""
    and #s <= 255
    and not s:find("[\r\n%z]")
end

local function ext_of(name)
  if type(name) ~= "string" then return "" end
  return string.lower(name:match("%.([%w%-]+)$") or "")
end

local function has_file_suffix(name)
  if not is_plausible_filename(name) then return false, "" end
  local ext = ext_of(name)
  if ext == "" or #ext > 12 then return false, "" end
  if ext == "json" or ext == "xml" or ext == "html" or ext == "txt" then
    return false, ext
  end
  return true, ext
end

local function collect_names(raw)
  local raw_names, clean_names, suffixed = {}, {}, {}
  if type(raw) == "table" then
    for i = 1, #raw do
      local v = raw[i]
      if type(v) == "string" and v ~= "" then
        raw_names[#raw_names + 1] = v
        if is_plausible_filename(v) then
          clean_names[#clean_names + 1] = v
        end
        local ok, ext = has_file_suffix(v)
        if ok then
          suffixed[#suffixed + 1] = v
        elseif ext ~= "" and is_plausible_filename(v) then
        end
      end
    end
  elseif type(raw) == "string" and raw ~= "" then
    raw_names[1] = raw
    if is_plausible_filename(raw) then clean_names[1] = raw end
    local ok_suf = has_file_suffix(raw)
    if ok_suf then suffixed[1] = raw end
  end
  return raw_names, clean_names, suffixed
end

local function cd_filename(cd)
  if type(cd) ~= "string" or cd == "" then return nil end
  local l = string.lower(cd)
  local fn = cd:match('filename%s*=%s*"([^"]+)"')
    or cd:match("filename%s*=%s*'([^']+)'")
    or cd:match("filename%s*=%s*([^;%s]+)")
  if not fn and l:find("filename%*", 1, true) then
    fn = cd:match("filename%*%s*=%s*[^']*''([^;%s]+)")
      or cd:match('filename%*%s*=%s*UTF%-8\'\'([^;%s]+)')
  end
  if fn then fn = (fn:gsub("^%s+", ""):gsub("%s+$", "")) end
  if fn == "" then return nil end
  return fn
end

local function cd_implies_upload(cd)
  local l = string.lower(cd or "")
  if l == "" then return false end
  if l:find("form%-data", 1, true) or l:find("attachment", 1, true) then
    return true
  end
  return cd_filename(cd) ~= nil
end

local NON_FILE_PAYLOAD_CT = {
  ["application/json"]                  = true,
  ["application/ld+json"]               = true,
  ["application/problem+json"]          = true,
  ["application/graphql"]                 = true,
  ["application/graphql-response+json"]   = true,
  ["application/x-www-form-urlencoded"] = true,
  ["application/xml"]                   = true,
  ["text/xml"]                          = true,
  ["application/soap+xml"]              = true,
  ["application/jwt"]                   = true,
  ["application/protobuf"]              = true,
  ["application/grpc"]                  = true,
  ["application/grpc+proto"]            = true,
  ["application/msgpack"]                 = true,
  ["application/cbor"]                  = true,
}

local function body_present(clen)
  if clen == 0 then return false end
  return true
end

local function body_large_enough_for_media(clen)
  if clen < 0 then return true end
  return clen >= MIN_MEDIA_BYTES
end

function inspect(ctx)
  local method = string.upper(tostring(ctx.method or ""))
  if method ~= "POST" and method ~= "PUT" and method ~= "PATCH" then
    return false
  end

  local raw_names, clean_names, suffixed = collect_names(ctx.upload_filenames)

  local ct = string.lower(tostring(ctx.content_type or ""))
  local base = ct:match("^%s*([^;]+)") or ""
  base = (base:gsub("%s+$", ""))
  local clen = tonumber(ctx.content_length) or -1
  local is_multipart = base:find("^multipart/", 1, false) ~= nil

  local header_cd = ctx:header("Content-Disposition") or ""
  local header_fn = cd_filename(header_cd)
  local header_upload_cd = cd_implies_upload(header_cd)
  local header_has_filename = header_fn ~= nil and is_plausible_filename(header_fn)

  ctx:log("upload_method", method)
  ctx:log("upload_content_type", base)
  ctx:log("upload_content_length", clen)
  ctx:log("upload_filenames_raw_count", #raw_names)
  ctx:log("upload_filenames", clean_names)
  ctx:log("upload_filenames_suffixed_count", #suffixed)
  ctx:log("upload_header_has_filename", header_has_filename)
  if header_fn then
    ctx:log("upload_header_filename", header_fn)
  end

  local function match(kind, detail, confidence, filename)
    ctx:log("upload_suspect_kind", kind)
    ctx:log("upload_suspect_detail", detail)
    ctx:log("upload_confidence", confidence or "high")
    ctx:log("upload_block_reason", kind .. ":" .. detail)
    filename = filename or (clean_names[1] or suffixed[1] or header_fn)
    if type(filename) == "string" and filename ~= "" then
      ctx:log("upload_suspect_filename", filename)
      local ext = ext_of(filename)
      if ext ~= "" then
        ctx:log("upload_suspect_extension", ext)
      end
    end
    return true
  end

  if #clean_names > 0 then
    return match("multipart_filename", clean_names[1], "high", clean_names[1])
  end
  if #suffixed > 0 then
    return match("multipart_filename_suffix", ext_of(suffixed[1]), "high", suffixed[1])
  end

  if header_has_filename and header_upload_cd then
    local ok_ext, ext = has_file_suffix(header_fn)
    if ok_ext or string.lower(header_cd):find("attachment", 1, true) then
      return match("header_disposition", ext ~= "" and ext or "attachment", "high", header_fn)
    end
  end

  if is_multipart or not body_present(clen) then
    return false
  end

  if base == "" or NON_FILE_PAYLOAD_CT[base] then
    return false
  end
  if base:find("^text/", 1, false) then
    return false
  end

  local binary_exact = {
    ["application/octet-stream"]     = true,
    ["application/pdf"]              = true,
    ["application/zip"]              = true,
    ["application/x-zip-compressed"] = true,
    ["application/gzip"]             = true,
    ["application/x-gzip"]           = true,
    ["application/x-tar"]            = true,
    ["application/x-7z-compressed"]  = true,
    ["application/vnd.rar"]          = true,
    ["application/msword"]           = true,
    ["application/x-msdownload"]     = true,
    ["application/vnd.microsoft.portable-executable"] = true,
  }
  if binary_exact[base] then
    return match("content_type", base, "medium")
  end

  if base:find("^application/vnd%.openxmlformats%-officedocument", 1, false) then
    return match("content_type", "ooxml", "medium")
  end
  if base:find("^application/vnd%.ms%-", 1, false) then
    return match("content_type", "ms_office", "medium")
  end
  if base:find("^application/vnd%.oasis%.opendocument", 1, false) then
    return match("content_type", "odf", "medium")
  end

  if base:find("^image/", 1, false)
    or base:find("^video/", 1, false)
    or base:find("^audio/", 1, false) then
    if body_large_enough_for_media(clen) then
      return match("content_type", base, "medium")
    end
    return false
  end

  return false
end