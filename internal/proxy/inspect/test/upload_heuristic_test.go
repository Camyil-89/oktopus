package inspect_test

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"oktopus/internal/proxy/inspect"
)

//go:embed testscripts/upload_file_heuristic.lua
var uploadFileHeuristicLua string

const uploadHeuristicRuleID = "018f0000-0000-7000-8000-000000000301"

func mustUploadHeuristicRunner(t *testing.T) *inspect.Runner {
	t.Helper()
	prog, err := inspect.BuildProgram([]inspect.RuleInput{{
		ID:     uuid.MustParse(uploadHeuristicRuleID),
		Name:   "upload-heuristic",
		Action: 0,
		Script: uploadFileHeuristicLua,
	}})
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	return inspect.NewRunner(prog)
}

func evalUploadRequest(t *testing.T, runner *inspect.Runner, req *http.Request) inspect.MatchResult {
	t.Helper()
	rc := inspect.RequestContextFromHTTP(context.Background(), req)
	inspect.AttachBodyMeta(&rc, req)
	res, err := runner.Eval(rc)
	if err != nil {
		t.Fatalf("eval: %v", err)
	}
	return res
}

func multipartUpload(t *testing.T, filename string, fileBody []byte, extraFields map[string]string) (ctype string, body []byte) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range extraFields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		fw, err := w.CreateFormFile("upload", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(fileBody); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return w.FormDataContentType(), buf.Bytes()
}

func TestUploadHeuristic_variants(t *testing.T) {
	runner := mustUploadHeuristicRunner(t)
	largePNG := bytes.Repeat([]byte{0x89}, 3000)

	tests := []struct {
		name    string
		method  string
		headers map[string]string
		body    []byte
		build   func(t *testing.T) (method string, headers map[string]string, body []byte)
		want    bool
	}{
		{
			name:   "GET no inspect",
			method: http.MethodGet,
			want:   false,
		},
		{
			name: "POST JSON API",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				b := []byte(`{"event":"ping"}`)
				return http.MethodPost, map[string]string{
					"Content-Type": "application/json",
				}, b
			},
			want: false,
		},
		{
			name: "POST form urlencoded",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				b := []byte("name=alice&role=user")
				return http.MethodPost, map[string]string{
					"Content-Type": "application/x-www-form-urlencoded",
				}, b
			},
			want: false,
		},
		{
			name: "POST multipart fields only",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				ct, b := multipartUpload(t, "", nil, map[string]string{"comment": "hello"})
				return http.MethodPost, map[string]string{"Content-Type": ct}, b
			},
			want: false,
		},
		{
			name: "POST multipart file pdf",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				ct, b := multipartUpload(t, "report.pdf", []byte("%PDF-1.4\n"), nil)
				return http.MethodPost, map[string]string{"Content-Type": ct}, b
			},
			want: true,
		},
		{
			name: "POST multipart filename txt exfil",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				ct, b := multipartUpload(t, "notes.txt", []byte("secret"), nil)
				return http.MethodPost, map[string]string{"Content-Type": ct}, b
			},
			want: true,
		},
		{
			name: "PUT attachment header bin",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPut, map[string]string{
					"Content-Type":        "application/octet-stream",
					"Content-Disposition": `attachment; filename="payload.bin"`,
				}, []byte{1, 2, 3}
			},
			want: true,
		},
		{
			name: "POST octet stream raw body",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPost, map[string]string{
					"Content-Type": "application/octet-stream",
				}, []byte("binary-blob")
			},
			want: true,
		},
		{
			name: "POST image png small beacon",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPost, map[string]string{
					"Content-Type": "image/png",
				}, []byte{0x89, 0x50, 0x4e, 0x47}
			},
			want: false,
		},
		{
			name: "POST image png large",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPost, map[string]string{
					"Content-Type": "image/png",
				}, largePNG
			},
			want: true,
		},
		{
			name: "POST empty body",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPost, map[string]string{
					"Content-Type": "application/octet-stream",
				}, nil
			},
			want: false,
		},
		{
			name: "PATCH office ooxml",
			build: func(t *testing.T) (string, map[string]string, []byte) {
				return http.MethodPatch, map[string]string{
					"Content-Type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
				}, []byte("PK\x03\x04")
			},
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			method, headers, body := tc.method, tc.headers, tc.body
			if tc.build != nil {
				method, headers, body = tc.build(t)
			}
			req := httptest.NewRequest(method, "http://example.com/upload", bytes.NewReader(body))
			for k, v := range headers {
				req.Header.Set(k, v)
			}
			req.ContentLength = int64(len(body))

			res := evalUploadRequest(t, runner, req)
			if res.Matched != tc.want {
				t.Fatalf("matched=%v want=%v rule=%+v logs=%v", res.Matched, tc.want, res.RuleID, res.RuleLogs)
			}
			if tc.want {
				if !res.Deny || res.RuleID != uploadHeuristicRuleID {
					t.Fatalf("deny outcome: %+v", res)
				}
				payload := res.RuleLogs[uploadHeuristicRuleID]
				if payload == nil || payload["upload_suspect_kind"] == nil {
					t.Fatalf("expected upload_suspect_kind in logs: %+v", payload)
				}
			}
		})
	}
}

func TestExtractUploadFilenames_multipart(t *testing.T) {
	ct, body := func() (string, []byte) {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("title", "x")
		fw, _ := w.CreateFormFile("f", "data.zip")
		_, _ = io.Copy(fw, strings.NewReader("ZIP"))
		_ = w.Close()
		return w.FormDataContentType(), buf.Bytes()
	}()
	req := httptest.NewRequest(http.MethodPost, "http://x/", bytes.NewReader(body))
	req.Header.Set("Content-Type", ct)
	rc := inspect.RequestContextFromHTTP(context.Background(), req)
	inspect.AttachBodyMeta(&rc, req)
	if len(rc.UploadFilenames) != 1 || rc.UploadFilenames[0] != "data.zip" {
		t.Fatalf("names: %v", rc.UploadFilenames)
	}
}