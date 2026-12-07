package aclrun

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"oktopus/attack-and-tests/poclib"
)

// minimalPEBody — MZ-заголовок для response_body_magic / префикса (не настоящий PE).
func minimalPEBody() []byte {
	b := make([]byte, 128)
	b[0], b[1] = 'M', 'Z'
	copy(b[2:], []byte("OKTOPUS_INSPECT_DOWNLOAD_LAB"))
	return b
}

func writeDownload(w http.ResponseWriter, contentType, disposition string, body []byte) {
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// startInspectDownloadHTTPLab — HTTP origin на 127.0.0.1:9090 для инспекции ответов (скачивание).
func startInspectDownloadHTTPLab() (func(), error) {
	pe := minimalPEBody()
	mux := http.NewServeMux()
	mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "PUBLIC_OK\n")
	})
	mux.HandleFunc("/download/safe.txt", func(w http.ResponseWriter, r *http.Request) {
		writeDownload(w, "text/plain", `attachment; filename="readme.txt"`, []byte("SAFE_DOWNLOAD\n"))
	})
	mux.HandleFunc("/download/by-ext/setup.exe", func(w http.ResponseWriter, r *http.Request) {
		writeDownload(w, "application/octet-stream",
			`attachment; filename="setup.exe"`, pe)
	})
	mux.HandleFunc("/download/by-magic", func(w http.ResponseWriter, r *http.Request) {
		writeDownload(w, "application/octet-stream", "", pe)
	})
	mux.HandleFunc("/download/disguised", func(w http.ResponseWriter, r *http.Request) {
		writeDownload(w, "text/plain",
			`attachment; filename="test.txt"`, pe)
	})
	mux.HandleFunc("/secret/data", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, poclib.SecretMarker+"\n")
	})

	srv := &http.Server{Addr: aclHTTPLabAddr, Handler: mux}
	ln, err := net.Listen("tcp", aclHTTPLabAddr)
	if err != nil {
		return nil, err
	}
	go func() { _ = srv.Serve(ln) }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := poclib.WaitListen(ctx, aclHTTPLabAddr); err != nil {
		ln.Close()
		return nil, err
	}
	return func() {
		shutdownCtx, c := context.WithTimeout(context.Background(), 3*time.Second)
		defer c()
		_ = srv.Shutdown(shutdownCtx)
	}, nil
}