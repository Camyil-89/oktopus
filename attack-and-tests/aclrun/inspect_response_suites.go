package aclrun

import "oktopus/attack-and-tests/setup"

// Lua-правило response: расширения + magic (как в шаблоне luaExamples, сокращённый список расширений).
const inspectScriptResponseBlockDownload = `local blocked_ext = {
  [".exe"]=true, [".msi"]=true, [".bat"]=true, [".cmd"]=true,
  [".ps1"]=true, [".scr"]=true, [".com"]=true, [".dll"]=true,
}
local blocked_magic = { pe=true, elf=true, macho=true, ole_compound=true }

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
  if (ctx.phase or "") ~= "response" then return false end
  local status = tonumber(ctx.status) or 0
  if status < 200 or status >= 400 then return false end

  local names = ctx.download_filenames or {}
  local magic = ctx.response_body_magic or {}
  local prefix = ctx.response_body_prefix or ""
  local hit, fname = has_blocked_name(names)
  local mhit, mlabel = has_blocked_magic(magic)
  local rct = string.lower(tostring(ctx.response_content_type or ""))
  local base = rct:match("^%s*([^;]+)") or ""
  base = (base:gsub("%s+$", ""))
  local cd = string.lower(tostring(ctx.response_content_disposition or ""))
  local is_attachment = cd:find("attachment", 1, true) ~= nil
  local guessed_name = primary_filename(names)

  ctx:log("download_status", status)
  ctx:log("download_content_type", base)
  ctx:log("download_filenames", names)
  ctx:log("download_body_magic", magic)
  ctx:log("download_is_attachment", is_attachment)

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
  if #prefix >= 2 and prefix:byte(1) == 0x4D and prefix:byte(2) == 0x5A then
    return match("magic", "pe_prefix", guessed_name)
  end
  return false
end`

const inspectRuleResponseDownloadID = "018f0000-0000-7000-8000-000000000201"

func InspectResponseDownload() InspectSuite {
	const labPort = 9090
	host := "localhost"
	return InspectSuite{
		Name:        "inspect-response-download",
		POCDir:      POCDir("inspect-response-download"),
		DownloadLab: true,
		Rules: []InspectRule{
			{
				ID:       inspectRuleResponseDownloadID,
				Name:     "block-dangerous-download",
				Script:   inspectScriptResponseBlockDownload,
				RuleType: "response",
				Action:   0,
				Enabled:  true,
				SortOrder: 0,
			},
		},
		Cases: []Case{
			{
				Name:        "response inspect allow safe txt",
				Input:       setup.EvaluateInput{SNI: host, Path: "/download/safe.txt", DstPort: labPort},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name:        "response inspect deny by extension .exe",
				Input:       setup.EvaluateInput{SNI: host, Path: "/download/by-ext/setup.exe", DstPort: labPort},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name:        "response inspect deny by PE magic (no .exe in name)",
				Input:       setup.EvaluateInput{SNI: host, Path: "/download/by-magic", DstPort: labPort},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name:        "response inspect deny disguised test.txt with MZ body",
				Input:       setup.EvaluateInput{SNI: host, Path: "/download/disguised", DstPort: labPort},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
		},
	}
}