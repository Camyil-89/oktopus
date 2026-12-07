/**
 * Встроенные примеры Lua для правил инспекции исходящих HTTP-запросов (MITM / http://).
 * Собственные шаблоны — в `luaExamples.custom.ts` (показываются первыми).
 * Каждый скрипт обязан определять function inspect(ctx).
 * Возврат false / "allow" — правило не сработало; true / "match" — сработало (действие из настроек правила).
 * Порядок: при совпадении «Запретить» — сразу блок; «Разрешить» — проверяем следующие правила.
 */

import type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";
import { INSPECT_LUA_CUSTOM_EXAMPLES } from "@/assets/inspect/luaExamples.custom";

export type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";

export const INSPECT_LUA_BUILTIN_EXAMPLES: InspectLuaExample[] = [
  {
    id: "any-file-upload-heuristic",
    title: "Похоже на отправку файла (эвристика по заголовкам)",
    description:
      "POST/PUT/PATCH: приоритет — filename в multipart/Content-Disposition (лимит тела 4 МБ). multipart без filename не считается загрузкой. JSON/form API и пустое тело — нет. Бинарные и офисные MIME — при ненулевом теле; image/video/audio — только если тело ≥ 2 КБ или длина неизвестна (chunked).",
    script: `local MIN_MEDIA_BYTES = 2048

local function is_plausible_filename(s)
  return type(s) == "string"
    and s ~= ""
    and #s <= 255
    and not s:find("[\\r\\n%z]")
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
          -- имя с «слабым» суффиксом — только в raw, не в suffixed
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

  -- 1. Multipart: только части с осмысленным filename (не голые поля формы).
  if #clean_names > 0 then
    return match("multipart_filename", clean_names[1], "high", clean_names[1])
  end
  if #suffixed > 0 then
    return match("multipart_filename_suffix", ext_of(suffixed[1]), "high", suffixed[1])
  end

  -- 2. Content-Disposition всего запроса (PUT binary, отдельные клиенты).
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
end`,
  },
];

/** Сначала `luaExamples.custom.ts`, затем встроенные. */
export const INSPECT_LUA_EXAMPLES: InspectLuaExample[] = [
  ...INSPECT_LUA_CUSTOM_EXAMPLES,
  ...INSPECT_LUA_BUILTIN_EXAMPLES,
];

export const INSPECT_LUA_RESPONSE_BUILTIN_EXAMPLES: InspectLuaExample[] = [
  {
    id: "download-executable-heuristic",
    title: "Похоже на скачивание исполняемого файла",
    description:
      "Расширения Windows/скрипты, Content-Type PE/MSI, magic-байты (PE/ELF/Mach-O/OLE) в первых 64 байтах тела. Не все форматы мира; .js/.jar дают ложные срабатывания — при необходимости сузьте список.",
    script: `local blocked_ext = {
  [".exe"]=true, [".msi"]=true, [".msp"]=true, [".mst"]=true, [".cab"]=true,
  [".dll"]=true, [".sys"]=true, [".drv"]=true, [".ocx"]=true, [".scr"]=true,
  [".com"]=true, [".pif"]=true, [".cpl"]=true, [".msc"]=true, [".hta"]=true,
  [".bat"]=true, [".cmd"]=true, [".ps1"]=true, [".psm1"]=true, [".psc1"]=true,
  [".vbs"]=true, [".vbe"]=true, [".js"]=true, [".jse"]=true, [".wsf"]=true,
  [".wsh"]=true, [".reg"]=true, [".inf"]=true, [".lnk"]=true, [".application"]=true,
  [".appref-ms"]=true, [".msix"]=true, [".appx"]=true, [".jar"]=true,
}

local blocked_magic = {
  pe = true, elf = true, macho = true, ole_compound = true,
}

local function ext_of(name)
  if type(name) ~= "string" then return "" end
  return string.lower(name:match("%.[%w%.%-]+$") or "")
end

local function has_blocked_name(names)
  if type(names) ~= "table" then return false, nil end
  for i = 1, #names do
    local ext = ext_of(names[i])
    if blocked_ext[ext] then
      return true, names[i]
    end
  end
  return false, nil
end

local function has_blocked_magic(magic)
  if type(magic) ~= "table" then return false, nil end
  for i = 1, #magic do
    local label = tostring(magic[i])
    if blocked_magic[label] then
      return true, label
    end
  end
  return false, nil
end

local function prefix_starts_with(prefix, b1, b2)
  if type(prefix) ~= "string" or #prefix < 2 then return false end
  return prefix:byte(1) == b1 and prefix:byte(2) == b2
end

local function primary_filename(names)
  if type(names) ~= "table" then return "" end
  for i = 1, #names do
    local n = names[i]
    if type(n) == "string" and n ~= "" then
      return n
    end
  end
  return ""
end

function inspect(ctx)
  if (ctx.phase or "") ~= "response" then
    return false
  end

  local status = tonumber(ctx.status) or 0
  if status < 200 or status >= 400 then
    return false
  end

  local rct = string.lower(tostring(ctx.response_content_type or ""))
  local base = rct:match("^%s*([^;]+)") or ""
  base = (base:gsub("%s+$", ""))

  local names = ctx.download_filenames or {}
  local magic = ctx.response_body_magic or {}
  local prefix = ctx.response_body_prefix or ""
  local hit, fname = has_blocked_name(names)
  local mhit, mlabel = has_blocked_magic(magic)
  local cd = string.lower(tostring(ctx.response_content_disposition or ""))
  local is_attachment = cd:find("attachment", 1, true) ~= nil

  ctx:log("download_status", status)
  ctx:log("download_content_type", base)
  ctx:log("download_filenames", names)
  ctx:log("download_body_magic", magic)
  ctx:log("download_is_attachment", is_attachment)

  local guessed_name = primary_filename(names)

  local function match(kind, detail, filename)
    filename = filename or guessed_name
    ctx:log("download_suspect_kind", kind)
    ctx:log("download_suspect_detail", detail)
    ctx:log("download_block_reason", kind .. ":" .. detail)
    if type(filename) == "string" and filename ~= "" then
      ctx:log("download_suspect_filename", filename)
      ctx:log("download_filename", filename)
      local ext = ext_of(filename)
      if ext ~= "" then
        ctx:log("download_suspect_extension", ext)
      end
    end
    return true
  end

  if hit then
    return match("extension", ext_of(fname), fname)
  end

  if mhit then
    return match("magic", mlabel, guessed_name)
  end

  if prefix_starts_with(prefix, 0x4D, 0x5A) then
    return match("magic", "pe_prefix", guessed_name)
  end

  if base == "application/x-msdownload"
    or base == "application/vnd.microsoft.portable-executable" then
    return match("content_type", base, guessed_name)
  end

  if base == "application/x-msi" or base == "application/x-ms-installer" then
    return match("content_type", base, guessed_name)
  end

  if is_attachment and base == "application/octet-stream" and (#names > 0 or #prefix > 0) then
    return match("octet_stream", "attachment_with_body", guessed_name)
  end

  return false
end`,
  },
];

export const INSPECT_LUA_RESPONSE_EXAMPLES: InspectLuaExample[] = [
  ...INSPECT_LUA_RESPONSE_BUILTIN_EXAMPLES,
];

export const INSPECT_LUA_API_REFERENCE = `Поля ctx (исходящий запрос, ctx.phase == "request"):
  ctx.phase           — "request"
  ctx.method          — GET, POST, …
  ctx.host            — SNI / Host
  ctx.path            — путь URL
  ctx.url             — полный URL
  ctx.content_type    — Content-Type
  ctx.content_length  — число (−1 если неизвестно)
  ctx.user            — имя proxy-auth
  ctx.client_ip       — адрес клиента
  ctx.groups          — таблица групп (1..n)
  ctx:header("Name")  — заголовок
  ctx:has_group("x")  — bool
  ctx.upload_filenames — таблица имён файлов (из заголовков и multipart-тела, лимит 4 МБ)
  ctx:log("key", value) — записать в extra журнала под id этого правила
  ctx:log({ key = value, ... }) — несколько полей сразу

Возврат inspect:
  false / nil / "allow" — правило не подошло
  true / "match"        — подошло (в правиле: запретить или разрешить)

Порядок правил: «Запретить» при совпадении останавливает проверку; «Разрешить» — только отмечает совпадение и идёт дальше. Whitelist: несколько «Разрешить» сверху, внизу жёсткие «Запретить».

Работает только когда прокси видит HTTP (режим MITM или http://). В tunnel HTTPS внутри туннеля не анализируется.`;

export const INSPECT_LUA_RESPONSE_API_REFERENCE = `Поля ctx (ответ origin, ctx.phase == "response"):
  Все поля запроса, как в инспекции исходящих: method, host, path, url, content_type (запроса),
  content_length (запроса), user, groups, ctx:header (заголовки запроса), upload_filenames (запроса).

  ctx.phase                      — "response"
  ctx.status                     — код HTTP ответа
  ctx.response_content_type      — Content-Type ответа
  ctx.response_content_length    — длина ответа (−1 если неизвестно)
  ctx.response_content_disposition — Content-Disposition ответа
  ctx:response_header("Name")    — заголовок ответа
  ctx.download_filenames         — имена из Disposition / multipart тела ответа (лимит 4 МБ)
  ctx.response_body_prefix       — первые до 64 байт тела (бинарная строка; string.byte)
  ctx.response_body_magic        — таблица меток: pe, elf, macho, zip, pdf, ole_compound
  ctx:log("key", value)          — в extra журнала (при блокировке ответа)
  Типичные ключи при совпадении (шаблон «исполняемое»):
    download_suspect_kind       — extension | magic | content_type | octet_stream
    download_suspect_detail     — что именно (pe, pe_prefix, .exe в расширении, …)
    download_suspect_filename   — имя из Disposition / тела, если есть
    download_filename           — то же (удобно в отчётах inspect_log.download_filename)
    download_suspect_extension  — суффикс файла при известном имени
    download_block_reason       — kind:detail (кратко)

Возврат inspect и порядок правил — те же, что для исходящих.
При «Запретить» клиент получает 403 вместо тела ответа.`;
