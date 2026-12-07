package inspect_test

import (
	"context"
	"net/http"
	"testing"

	"oktopus/internal/proxy/hooks"
	"oktopus/internal/proxy/inspect"
	"oktopus/internal/proxy/observe"
)

func TestHTTPMiddleware_websocketGET_uploadHeuristicAllows(t *testing.T) {
	runner := mustUploadHeuristicRunner(t)
	mw := inspect.HTTPMiddleware(runner, nil, true)

	req, err := http.NewRequest(http.MethodGet, "http://localhost:9080/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Sec-WebSocket-Version", "13")

	ctx := observe.WithACLAllowPassed(context.Background())
	ctx = observe.WithACLDecision(ctx, observe.ACLDecision{RuleRef: "http_access allow public"})
	req = req.WithContext(ctx)

	dec := mw(ctx, req)
	if dec.Handled() && !dec.Allow {
		t.Fatal("expected allow for WebSocket GET through upload heuristic")
	}
}

func TestHTTPMiddleware_websocketGET_skipsInspectEvenWhenRuleWouldDeny(t *testing.T) {
	prog, err := inspect.BuildProgram([]inspect.RuleInput{{
		Name:   "deny-all-get",
		Action: 0,
		Script: `function inspect(ctx) return true end`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	mw := inspect.HTTPMiddleware(inspect.NewRunner(prog), nil, true)

	req, err := http.NewRequest(http.MethodGet, "http://localhost:9080/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")

	ctx := observe.WithACLAllowPassed(context.Background())
	ctx = observe.WithACLDecision(ctx, observe.ACLDecision{RuleRef: "http_access allow public"})
	req = req.WithContext(ctx)

	if dec := mw(ctx, req); dec.Handled() && !dec.Allow {
		t.Fatal("WebSocket upgrade must bypass request inspect")
	}
}

func TestHTTPMiddleware_websocketGET_chainSimulate(t *testing.T) {
	runner := mustUploadHeuristicRunner(t)
	inspectMW := inspect.HTTPMiddleware(runner, nil, true)
	chain := func(ctx context.Context, req *http.Request) hooks.Decision {
		ctx = observe.WithACLAllowPassed(ctx)
		ctx = observe.WithACLDecision(ctx, observe.ACLDecision{RuleRef: "http_access allow public"})
		req = req.WithContext(ctx)
		return inspectMW(ctx, req)
	}

	req, err := http.NewRequest(http.MethodGet, "http://localhost:9080/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")

	if d := chain(context.Background(), req); d.Handled() && !d.Allow {
		t.Fatalf("inspect denied websocket upgrade")
	}
}