package aclrun

import (
	"bytes"
	"mime/multipart"
)

func multipartProbeBody(filename string, filePayload []byte, fields map[string]string) (contentType string, body []byte) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if filename != "" {
		fw, _ := w.CreateFormFile("file", filename)
		_, _ = fw.Write(filePayload)
	}
	_ = w.Close()
	return w.FormDataContentType(), buf.Bytes()
}