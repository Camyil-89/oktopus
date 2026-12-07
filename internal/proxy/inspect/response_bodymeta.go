package inspect

import (
	"bytes"
	"io"
	stdhttp "net/http"
	"strings"
)

// AttachResponseBodyMeta читает тело ответа (с лимитом), восстанавливает res.Body, заполняет имена файлов.
func AttachResponseBodyMeta(c *ResponseContext, res *stdhttp.Response) {
	if c == nil || res == nil || res.Body == nil {
		return
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxInspectBodyBytes))
	if err != nil {
		res.Body = io.NopCloser(bytes.NewReader(body))
		return
	}
	res.Body = io.NopCloser(bytes.NewReader(body))
	if len(body) == 0 {
		return
	}
	ct := strings.TrimSpace(res.Header.Get("Content-Type"))
	c.DownloadFilenames = extractUploadFilenames(body, ct, res.Header)
	c.BodyPrefix = bodyPrefix(body)
	c.BodyMagic = DetectBodyMagic(c.BodyPrefix)
}