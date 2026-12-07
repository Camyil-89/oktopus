package inspect

import lua "github.com/yuin/gopher-lua"

func (r *Runner) runRules(
	L *lua.LState,
	pushCtx func(scratch *map[string]any),
) (MatchResult, error) {
	if r.Empty() {
		return MatchResult{}, nil
	}
	var lastAllow MatchResult
	var ruleLogs map[string]map[string]any

	for i, rule := range r.program.rules {
		fn := L.GetGlobal(r.program.functionNames[i])
		if fn.Type() != lua.LTFunction {
			continue
		}
		var scratch map[string]any
		L.Push(fn)
		pushCtx(&scratch)
		if err := L.PCall(1, 1, nil); err != nil {
			if ruleLogs == nil {
				ruleLogs = make(map[string]map[string]any)
			}
			return MatchResult{RuleLogs: ruleLogs}, err
		}
		matched := false
		if L.GetTop() > 0 {
			matched = inspectReturnMatched(L, 1)
			L.Pop(1)
		}
		if len(scratch) > 0 {
			if ruleLogs == nil {
				ruleLogs = make(map[string]map[string]any)
			}
			ruleLogs[rule.ID.String()] = scratch
		}
		if !matched {
			continue
		}
		if rule.Action == 0 {
			if ruleLogs == nil {
				ruleLogs = make(map[string]map[string]any)
			}
			return MatchResult{
				Matched:        true,
				Deny:           true,
				RuleID:         rule.ID.String(),
				RuleName:       rule.Name,
				MarkSuspicious: rule.MarkSuspicious,
				RuleLogs:       ruleLogs,
			}, nil
		}
		lastAllow = MatchResult{
			Matched:        true,
			Deny:           false,
			RuleID:         rule.ID.String(),
			RuleName:       rule.Name,
			MarkSuspicious: rule.MarkSuspicious,
			RuleLogs:       ruleLogs,
		}
	}
	if lastAllow.Matched {
		if ruleLogs == nil {
			ruleLogs = make(map[string]map[string]any)
		}
		lastAllow.RuleLogs = ruleLogs
		return lastAllow, nil
	}
	if len(ruleLogs) > 0 {
		return MatchResult{RuleLogs: ruleLogs}, nil
	}
	return MatchResult{}, nil
}

func (r *Runner) withState(fn func(L *lua.LState) (MatchResult, error)) (MatchResult, error) {
	if r.Empty() {
		return MatchResult{}, nil
	}
	L, ok := r.pool.Get().(*lua.LState)
	if !ok {
		L = lua.NewState()
		_ = L.DoString(r.program.source)
	}
	defer r.pool.Put(L)
	return fn(L)
}