package acl_test

import (
	"context"
	stdhttp "net/http"
	"testing"

	"oktopus/internal/proxy/acl"
	"oktopus/internal/proxy/observe"
)

func TestPolicyRequestFromHTTP_CONNECTDestFallback(t *testing.T) {
	eng := mustEngineFromSquid(t, `
acl public dstdomain localhost
acl all all
http_access allow public
http_access deny all
`)
	mw := eng.Hooks(nil, true).OnHTTPRequest

	ctx := observe.WithCONNECTDestHostPort(context.Background(), "localhost:9443")
	req, err := stdhttp.NewRequest(stdhttp.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(ctx)

	dec := mw(context.Background(), req)
	if !dec.Allow {
		t.Fatal("expected allow via CONNECT dest host when URL/Host empty")
	}
}

func TestPolicyRequestFromHTTP_fieldsCONNECTDest(t *testing.T) {
	ctx := observe.WithCONNECTDestHostPort(context.Background(), "localhost:9443")
	req, err := stdhttp.NewRequest(stdhttp.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(ctx)
	pr := acl.PolicyRequestFromHTTP(context.Background(), req)
	if pr.Host != "localhost" {
		t.Fatalf("host=%q want localhost", pr.Host)
	}
	if pr.DstPort != 9443 {
		t.Fatalf("dstPort=%d want 9443", pr.DstPort)
	}
}