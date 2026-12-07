package aclrun

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"

	"oktopus/attack-and-tests/poclib"
)

// startInspectUploadHTTPLab — origin для POST/PUT upload probe.
func startInspectUploadHTTPLab() (func(), error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload/echo", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 8<<20))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("UPLOAD_OK\n"))
	})
	mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("PUBLIC_OK\n"))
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