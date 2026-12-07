package inspect

import (
	stdhttp "net/http"
	"strings"
)

// ResponseContext — запрос + ответ origin для Lua-инспекции ответа.
type ResponseContext struct {
	Request RequestContext
	Status  int
	// ContentType ответа (без параметров после ; — в Lua как response_content_type).
	ContentType   string
	ContentLength int64
	// ContentDisposition — заголовок Content-Disposition ответа целиком.
	ContentDisposition string
	DownloadFilenames  []string
	BodyPrefix         []byte
	BodyMagic          []string
	responseHeaders    stdhttp.Header
}

func ResponseContextFromHTTP(reqCtx RequestContext, res *stdhttp.Response) ResponseContext {
	if res == nil {
		return ResponseContext{Request: reqCtx}
	}
	ct := strings.TrimSpace(res.Header.Get("Content-Type"))
	cd := strings.TrimSpace(res.Header.Get("Content-Disposition"))
	cl := res.ContentLength
	if cl < 0 {
		if v := strings.TrimSpace(res.Header.Get("Content-Length")); v != "" {
			// число разберёт Lua как content_length при необходимости; здесь оставляем -1
			_ = v
		}
	}
	return ResponseContext{
		Request:            reqCtx,
		Status:             res.StatusCode,
		ContentType:        ct,
		ContentLength:      cl,
		ContentDisposition: cd,
		responseHeaders:    res.Header,
	}
}

func (c ResponseContext) ResponseHeader(name string) string {
	if c.responseHeaders == nil {
		return ""
	}
	return strings.TrimSpace(c.responseHeaders.Get(name))
}