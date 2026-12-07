package inspect

import (
	lua "github.com/yuin/gopher-lua"
)

type requestContextFuncs struct {
	header   *lua.LFunction
	hasGroup *lua.LFunction
}

type responseContextFuncs struct {
	requestContextFuncs
	responseHeader *lua.LFunction
}

func newRequestContextFuncs(L *lua.LState, c RequestContext) requestContextFuncs {
	return requestContextFuncs{
		header: L.NewFunction(func(L *lua.LState) int {
			name := luaStringArg(L, 1)
			L.Push(lua.LString(c.Header(name)))
			return 1
		}),
		hasGroup: L.NewFunction(func(L *lua.LState) int {
			name := luaStringArg(L, 1)
			if c.HasGroup(name) {
				L.Push(lua.LTrue)
			} else {
				L.Push(lua.LFalse)
			}
			return 1
		}),
	}
}

func pushRequestContext(L *lua.LState, c RequestContext, logScratch *map[string]any, funcs requestContextFuncs) {
	t := L.NewTable()
	L.SetField(t, "phase", lua.LString("request"))
	L.SetField(t, "method", lua.LString(c.Method))
	L.SetField(t, "host", lua.LString(c.Host))
	L.SetField(t, "path", lua.LString(c.Path))
	L.SetField(t, "url", lua.LString(c.URL))
	L.SetField(t, "content_type", lua.LString(c.ContentType))
	L.SetField(t, "content_length", lua.LNumber(c.ContentLength))
	L.SetField(t, "user", lua.LString(c.User))
	L.SetField(t, "client_ip", lua.LString(c.ClientIP))

	groups := L.NewTable()
	for i, g := range c.Groups {
		groups.RawSetInt(i+1, lua.LString(g))
	}
	L.SetField(t, "groups", groups)

	names := L.NewTable()
	for i, name := range c.UploadFilenames {
		names.RawSetInt(i+1, lua.LString(name))
	}
	L.SetField(t, "upload_filenames", names)

	L.SetField(t, "header", funcs.header)
	L.SetField(t, "has_group", funcs.hasGroup)
	L.SetField(t, "log", L.NewFunction(func(L *lua.LState) int {
		idx := 1
		if L.Get(idx).Type() == lua.LTTable {
			idx++
		}
		if L.GetTop() < idx {
			return 0
		}
		mergeLogScratch(logScratch, L, idx)
		return 0
	}))

	L.Push(t)
}

func newResponseContextFuncs(L *lua.LState, c ResponseContext) responseContextFuncs {
	req := newRequestContextFuncs(L, c.Request)
	return responseContextFuncs{
		requestContextFuncs: req,
		responseHeader: L.NewFunction(func(L *lua.LState) int {
			name := luaStringArg(L, 1)
			L.Push(lua.LString(c.ResponseHeader(name)))
			return 1
		}),
	}
}

func pushResponseContext(L *lua.LState, c ResponseContext, logScratch *map[string]any, funcs responseContextFuncs) {
	pushRequestContext(L, c.Request, logScratch, funcs.requestContextFuncs)
	t, ok := L.Get(-1).(*lua.LTable)
	if !ok {
		return
	}
	L.SetField(t, "phase", lua.LString("response"))
	L.SetField(t, "status", lua.LNumber(c.Status))
	L.SetField(t, "response_content_type", lua.LString(c.ContentType))
	L.SetField(t, "response_content_length", lua.LNumber(c.ContentLength))
	L.SetField(t, "response_content_disposition", lua.LString(c.ContentDisposition))
	L.SetField(t, "response_header", funcs.responseHeader)

	names := L.NewTable()
	for i, name := range c.DownloadFilenames {
		names.RawSetInt(i+1, lua.LString(name))
	}
	L.SetField(t, "download_filenames", names)

	if len(c.BodyPrefix) > 0 {
		L.SetField(t, "response_body_prefix", lua.LString(c.BodyPrefix))
	} else {
		L.SetField(t, "response_body_prefix", lua.LString(""))
	}
	magic := L.NewTable()
	for i, label := range c.BodyMagic {
		magic.RawSetInt(i+1, lua.LString(label))
	}
	L.SetField(t, "response_body_magic", magic)
}

// luaStringArg — первый аргумент строки с учётом вызова ctx:fn("x") (self таблица на стеке).
func luaStringArg(L *lua.LState, idx int) string {
	if L.Get(idx).Type() == lua.LTTable {
		idx++
	}
	return L.CheckString(idx)
}

func tableStringField(t *lua.LTable, key string) string {
	v := t.RawGetString(key)
	if s, ok := v.(lua.LString); ok {
		return string(s)
	}
	return ""
}
