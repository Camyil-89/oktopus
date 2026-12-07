package acl

import (
	"context"
	"net"
	stdhttp "net/http"
	"strings"
	"time"

	"oktopus/internal/proxy/auth"
	"oktopus/internal/proxy/observe"
)

// PolicyRequest — единый вход в http_access для CONNECT, plain HTTP, HTTPS MITM и WebSocket
// (WS = HTTP GET upgrade; те же поля, что PolicyRequestFromHTTP).
type PolicyRequest struct {
	Host    string // host для dstdomain / dst (без порта)
	Path    string
	SrcIP   net.IP
	DstPort int
}

// PolicyEvalResult — итог EvaluatePolicy.
type PolicyEvalResult struct {
	Allow   bool
	RuleRef string
	Fields  RequestFields
	Spend   time.Duration
	Prepare time.Duration
	Engine  time.Duration
	Timing  EngineTiming
}

// PolicyRequestFromConnect собирает поля из CONNECT host:port (минимальный запрос).
func PolicyRequestFromConnect(ctx context.Context, hostPort string) PolicyRequest {
	return PolicyRequest{
		Host:    hostOnly(hostPort),
		Path:    "/",
		SrcIP:   ParseClientIP(observe.RemoteAddrFromContext(ctx)),
		DstPort: ParseDstPort(hostPort),
	}
}

// PolicyEvalContext — контекст с MITM/CONNECT полями и auth (req.Context() приоритетнее ctx middleware).
func PolicyEvalContext(ctx context.Context, req *stdhttp.Request) context.Context {
	if req != nil && req.Context() != nil {
		return req.Context()
	}
	if ctx != nil {
		return ctx
	}
	return context.Background()
}

// PolicyRequestFromHTTP собирает поля из *http.Request (богаче: URL, Host, path, SNI из контекста MITM).
func PolicyRequestFromHTTP(ctx context.Context, req *stdhttp.Request) PolicyRequest {
	policyCtx := PolicyEvalContext(ctx, req)
	tools := observe.RequestToolsFor(policyCtx, req)
	host := strings.TrimSpace(observe.PolicyHostFromRequest(req, tools.SNI()))
	if host == "" {
		if hp := observe.CONNECTDestHostPortFromContext(policyCtx); hp != "" {
			host = hostOnly(hp)
		}
	}
	if host == "" {
		host = strings.TrimSpace(observe.MITMClientHelloSNIFromContext(policyCtx))
	}
	path := tools.Path()
	if path == "" {
		path = "/"
	}
	src := ParseClientIP(req.RemoteAddr)
	if src == nil {
		src = ParseClientIP(observe.RemoteAddrFromContext(policyCtx))
	}
	if src == nil {
		src = ParseClientIP(observe.RemoteAddrFromContext(ctx))
	}
	dstPort := httpDstPort(req)
	if dstPort == 0 {
		if hp := observe.CONNECTDestHostPortFromContext(policyCtx); hp != "" {
			dstPort = ParseDstPort(hp)
		}
	}
	return PolicyRequest{
		Host:    host,
		Path:    path,
		SrcIP:   src,
		DstPort: dstPort,
	}
}

func (pr PolicyRequest) requestFields() RequestFields {
	return RequestFields{
		SNI:     pr.Host,
		Path:    pr.Path,
		SrcIP:   pr.SrcIP,
		DstPort: pr.DstPort,
	}
}

// EvaluatePolicy — единственная точка decide+dst-resolve для всех транспортов.
// skip — как connectSkipRuleTypes (PORT-only на CONNECT и т.д.).
func (e *Engine) EvaluatePolicy(ctx context.Context, id auth.Identity, pr PolicyRequest, skip map[RuleType]bool) PolicyEvalResult {
	start := time.Now()
	fields := pr.requestFields()
	if e != nil && e.usesDst && needsDstResolve(skip) {
		fields = EnrichRequestFieldsDst(ctx, fields)
	}
	prepareEnd := time.Now()
	var etm EngineTiming
	allow, ruleRef, _ := e.decideWithRuleRef(id, fields, &etm, skip)
	decideEnd := time.Now()
	return PolicyEvalResult{
		Allow:   allow,
		RuleRef: ruleRef,
		Fields:  fields,
		Spend:   time.Since(start),
		Prepare: prepareEnd.Sub(start),
		Engine:  decideEnd.Sub(prepareEnd),
		Timing:  etm,
	}
}

// ConnectSkipFromContext — skip-маска для EvaluatePolicy на CONNECT.
func ConnectSkipFromContext(ctx context.Context) map[RuleType]bool {
	return connectSkipRuleTypes(ctx)
}
