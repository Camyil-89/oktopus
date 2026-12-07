package inspect

import (
	"context"
	"io"
	stdhttp "net/http"
	"time"

	"oktopus/internal/proxy/accesslog"
	"oktopus/internal/proxy/hooks"
	"oktopus/internal/proxy/metrics"
	"oktopus/internal/proxy/observe"
	"oktopus/internal/proxy/wsproxy"
)

// HTTPMiddleware — Lua-инспекция только после ACL allow (см. observe.ACLAllowPassed).
// enabled — false в режиме tunnel (без MITM исходящий HTTPS не разбирается).
func HTTPMiddleware(runner *Runner, rec accesslog.Recorder, enabled bool) hooks.HTTPRequestMiddleware {
	if !enabled {
		return nil
	}
	return func(ctx context.Context, req *stdhttp.Request) hooks.Decision {
		if req == nil || !observe.ACLAllowPassed(req.Context()) {
			return hooks.AllowDecision()
		}
		// RFC 6455 upgrade — не HTTP-тело/upload; request-инспекция не применяется (как 101 в response).
		if wsproxy.IsWebSocketUpgrade(req) {
			aclDec, _ := observe.ACLDecisionFrom(req.Context())
			metrics.ObserveInspectWithPolicy(ctx, 0, metrics.InspectParts{}, aclDec.Spend)
			if rec != nil {
				rec.Record(accesslog.FinalHTTPEntryAfterACL(ctx, req, aclDec.RuleRef, aclDec.Spend))
			}
			return hooks.AllowDecision()
		}
		aclDec, _ := observe.ACLDecisionFrom(req.Context())

		record := func(out accesslog.InspectHTTPOutcome) {
			if rec == nil {
				return
			}
			if runner == nil || runner.Empty() {
				rec.Record(accesslog.FinalHTTPEntryAfterACL(ctx, req, aclDec.RuleRef, aclDec.Spend))
				return
			}
			rec.Record(accesslog.FinalHTTPEntryAfterInspect(ctx, req, aclDec.RuleRef, aclDec.Spend, out))
		}

		if runner == nil || runner.Empty() {
			metrics.ObserveInspectWithPolicy(ctx, 0, metrics.InspectParts{}, aclDec.Spend)
			record(accesslog.InspectHTTPOutcome{})
			return hooks.AllowDecision()
		}

		start := time.Now()
		hookCtx := ctx
		if req != nil {
			if c := req.Context(); c != nil {
				hookCtx = c
			}
		}
		rc := RequestContextFromHTTP(hookCtx, req)
		prepareEnd := time.Now()
		AttachBodyMeta(&rc, req)
		bodyEnd := time.Now()
		res, err := runner.Eval(rc)
		evalEnd := time.Now()

		inspectSpend := evalEnd.Sub(start)
		parts := metrics.InspectParts{
			Prepare: prepareEnd.Sub(start),
			Body:    bodyEnd.Sub(prepareEnd),
			Eval:    evalEnd.Sub(bodyEnd),
		}
		metrics.ObserveInspectWithPolicy(hookCtx, inspectSpend, parts, aclDec.Spend+inspectSpend)

		out := accesslog.InspectHTTPOutcome{
			Spend:          inspectSpend,
			Matched:        res.Matched,
			Deny:           res.Deny,
			RuleID:         res.RuleID,
			RuleName:       res.RuleName,
			MarkSuspicious: res.MarkSuspicious,
			Err:            err,
			RuleLogs:       res.RuleLogs,
		}
		record(out)

		if err != nil {
			metrics.ObserveInspectDeny(hookCtx)
			return hooks.DenyDecision()
		}
		if res.Matched && res.Deny {
			metrics.ObserveInspectDeny(hookCtx)
			return hooks.DenyDecision()
		}
		return hooks.AllowDecision()
	}
}

// HTTPResponseMiddleware — Lua-инспекция ответа origin после ACL allow на запросе.
func HTTPResponseMiddleware(runner *Runner, rec accesslog.Recorder, enabled bool) hooks.HTTPResponseMiddleware {
	if !enabled {
		return nil
	}
	return func(ctx context.Context, req *stdhttp.Request, res *stdhttp.Response) hooks.Decision {
		if req == nil || res == nil || !observe.ACLAllowPassed(req.Context()) {
			return hooks.AllowDecision()
		}
		if res.StatusCode == stdhttp.StatusSwitchingProtocols {
			return hooks.AllowDecision()
		}
		aclDec, _ := observe.ACLDecisionFrom(req.Context())

		if runner == nil || runner.Empty() {
			return hooks.AllowDecision()
		}

		start := time.Now()
		hookCtx := ctx
		if c := req.Context(); c != nil {
			hookCtx = c
		}
		reqCtx := RequestContextFromHTTP(hookCtx, req)
		respCtx := ResponseContextFromHTTP(reqCtx, res)
		prepareEnd := time.Now()
		AttachResponseBodyMeta(&respCtx, res)
		bodyEnd := time.Now()
		match, err := runner.EvalResponse(respCtx)
		evalEnd := time.Now()

		inspectSpend := evalEnd.Sub(start)
		parts := metrics.InspectParts{
			Prepare: prepareEnd.Sub(start),
			Body:    bodyEnd.Sub(prepareEnd),
			Eval:    evalEnd.Sub(bodyEnd),
		}
		metrics.ObserveInspectWithPolicy(hookCtx, inspectSpend, parts, aclDec.Spend+inspectSpend)

		out := accesslog.InspectHTTPOutcome{
			Spend:          inspectSpend,
			Matched:        match.Matched,
			Deny:           match.Deny,
			RuleID:         match.RuleID,
			RuleName:       match.RuleName,
			MarkSuspicious: match.MarkSuspicious,
			Err:            err,
			RuleLogs:       match.RuleLogs,
		}
		shouldLog := err != nil || (match.Matched && match.Deny) || (match.Matched && match.MarkSuspicious)
		if shouldLog && rec != nil {
			rec.Record(accesslog.FinalHTTPEntryAfterInspect(hookCtx, req, aclDec.RuleRef, aclDec.Spend, out))
		}

		if err != nil {
			drainResponseBody(res)
			metrics.ObserveInspectDeny(hookCtx)
			return hooks.DenyDecision()
		}
		if match.Matched && match.Deny {
			drainResponseBody(res)
			metrics.ObserveInspectDeny(hookCtx)
			return hooks.DenyDecision()
		}
		return hooks.AllowDecision()
	}
}

func drainResponseBody(res *stdhttp.Response) {
	if res == nil || res.Body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	res.Body = stdhttp.NoBody
}
