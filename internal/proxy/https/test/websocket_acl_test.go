package https_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/websocket"

	"oktopus/internal/proxy/acl/squid"
	"oktopus/internal/proxy/hooks"
	"oktopus/internal/proxy/inspect"
	proxyhttps "oktopus/internal/proxy/https"
)

const websocketPOCACL = `
acl public dstdomain localhost
acl all all
http_access allow public
http_access deny all
ssl_verify skip public
ssl_verify require all
`

func TestMITMWebSocketUpgrade_ACLAllowLocalhost(t *testing.T) {
	if testing.Short() {
		t.Skip("MITM integration")
	}
	runMITMWebSocketWithHooks(t, websocketPOCACL, nil)
}

func TestMITMWebSocketUpgrade_ACLAndUploadInspect(t *testing.T) {
	if testing.Short() {
		t.Skip("MITM integration")
	}
	prog, err := inspect.BuildProgram([]inspect.RuleInput{{
		Name:   "upload-heuristic",
		Action: 0,
		Script: uploadHeuristicForHTTPSST(t),
	}})
	if err != nil {
		t.Fatal(err)
	}
	inspectMW := inspect.HTTPMiddleware(inspect.NewRunner(prog), nil, true)
	chain := func(ctx context.Context, req *stdhttp.Request) hooks.Decision {
		return inspectMW(ctx, req)
	}
	runMITMWebSocketWithHooks(t, websocketPOCACL, chain)
}

func uploadHeuristicForHTTPSST(t *testing.T) string {
	t.Helper()
	// Same script as attack-and-tests/aclrun/testdata (inline minimal check via inspect tests).
	return `function inspect(ctx)
  local method = string.upper(tostring(ctx.method or ""))
  if method ~= "POST" and method ~= "PUT" and method ~= "PATCH" then
    return false
  end
  return false
end`
}

func runMITMWebSocketWithHooks(t *testing.T, aclText string, afterACL hooks.HTTPRequestMiddleware) {
	t.Helper()

	origin := httptest.NewTLSServer(websocket.Handler(func(ws *websocket.Conn) {
		var msg string
		if err := websocket.Message.Receive(ws, &msg); err != nil {
			return
		}
		_ = websocket.Message.Send(ws, "echo:"+msg)
	}))
	defer origin.Close()

	originHost := origin.Listener.Addr().String()

	eng, err := squid.Compile(aclText, nil)
	if err != nil {
		t.Fatal(err)
	}
	aclH := eng.Hooks(nil, false)
	onHTTP := aclH.OnHTTPRequest
	if afterACL != nil {
		prev := onHTTP
		onHTTP = func(ctx context.Context, req *stdhttp.Request) hooks.Decision {
			if prev != nil {
				if d := prev(ctx, req); d.Handled() {
					return d
				}
			}
			return afterACL(ctx, req)
		}
	}

	ca, pool := testCA(t)
	mitm := &proxyhttps.MITM{
		CA:                ca,
		Hooks:             &hooks.Hooks{OnHTTPRequest: onHTTP, OnConnect: aclH.OnConnect},
		OutboundTransport: origin.Client().Transport,
	}
	proxyAddr := startCONNECTProxy(t, mitm)

	conn := tls.Client(
		dialCONNECT(t, proxyAddr, "localhost:"+originHost[stringsLastColon(originHost)+1:]),
		&tls.Config{
			RootCAs:    pool,
			ServerName: "localhost",
			MinVersion: tls.VersionTLS12,
		},
	)
	defer conn.Close()
	if err := conn.Handshake(); err != nil {
		t.Fatal(err)
	}

	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	secKey := base64.StdEncoding.EncodeToString(key)
	host := "localhost:" + originHost[stringsLastColon(originHost)+1:]
	req := fmt.Sprintf(
		"GET / HTTP/1.1\r\nHost: %s\r\nOrigin: https://%s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		host, host, secKey,
	)
	if _, err := io.WriteString(conn, req); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(conn)
	res, err := stdhttp.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != stdhttp.StatusSwitchingProtocols {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		res.Body.Close()
		t.Fatalf("status %d body %q", res.StatusCode, body)
	}
	res.Body.Close()
}

func stringsLastColon(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ':' {
			return i
		}
	}
	return -1
}