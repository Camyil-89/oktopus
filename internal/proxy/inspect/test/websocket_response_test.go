package inspect_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"oktopus/internal/proxy/inspect"
	"oktopus/internal/proxy/observe"
)

// Lua from attack-and-tests/aclrun/inspect_response_suites.go (block downloads).
const blockDownloadLua = `function inspect(ctx)
  if (ctx.phase or "") ~= "response" then return false end
  local status = tonumber(ctx.status) or 0
  if status < 200 or status >= 400 then return false end
  return false
end`

func TestHTTPResponseMiddleware_status101Allows(t *testing.T) {
	prog, err := inspect.BuildProgram([]inspect.RuleInput{{
		ID:     uuid.New(),
		Name:   "block-dangerous-download",
		Action: 0,
		Script: blockDownloadLua,
	}})
	if err != nil {
		t.Fatal(err)
	}
	mw := inspect.HTTPResponseMiddleware(inspect.NewRunner(prog), nil, true)

	req, err := http.NewRequest(http.MethodGet, "http://localhost:9080/", nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := observe.WithACLAllowPassed(context.Background())
	ctx = observe.WithACLDecision(ctx, observe.ACLDecision{RuleRef: "allow"})
	req = req.WithContext(ctx)

	res := &http.Response{
		StatusCode: http.StatusSwitchingProtocols,
		Status:     "101 Switching Protocols",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       http.NoBody,
	}

	if d := mw(ctx, req, res); d.Handled() && !d.Allow {
		t.Fatal("response inspect must not deny 101 Switching Protocols")
	}
}