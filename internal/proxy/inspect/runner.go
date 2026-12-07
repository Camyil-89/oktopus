package inspect

import (
	"strings"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

// MatchResult — итог проверки одного запроса.
type MatchResult struct {
	Matched  bool
	Deny     bool
	RuleID   string
	RuleName string
	// MarkSuspicious — правило с флагом «пометить подозрительным» совпало.
	MarkSuspicious bool
	// RuleLogs — данные ctx:log по id правила (пишутся в extra журнала).
	RuleLogs map[string]map[string]any
}

// Runner выполняет Lua-правила на исходящих запросах.
type Runner struct {
	program *Program
	pool    sync.Pool
}

func NewRunner(program *Program) *Runner {
	if program == nil {
		program = &Program{}
	}
	r := &Runner{program: program}
	r.pool.New = func() any {
		L := lua.NewState()
		if program.source != "" {
			_ = L.DoString(program.source)
		}
		return L
	}
	return r
}

func (r *Runner) Empty() bool {
	return r == nil || len(r.program.rules) == 0
}

func (r *Runner) RuleCount() int {
	if r == nil || r.program == nil {
		return 0
	}
	return len(r.program.rules)
}

// Eval прогоняет правила по порядку: DENY при совпадении — сразу выход;
// ALLOW при совпадении — продолжаем; если DENY не сработал — итог ALLOW.
func (r *Runner) Eval(c RequestContext) (MatchResult, error) {
	c.Method = strings.ToUpper(c.Method)
	return r.withState(func(L *lua.LState) (MatchResult, error) {
		ctxFuncs := newRequestContextFuncs(L, c)
		return r.runRules(L, func(scratch *map[string]any) {
			pushRequestContext(L, c, scratch, ctxFuncs)
		})
	})
}

// EvalResponse — те же правила и семантика, контекст запроса + ответ origin.
func (r *Runner) EvalResponse(c ResponseContext) (MatchResult, error) {
	c.Request.Method = strings.ToUpper(c.Request.Method)
	return r.withState(func(L *lua.LState) (MatchResult, error) {
		ctxFuncs := newResponseContextFuncs(L, c)
		return r.runRules(L, func(scratch *map[string]any) {
			pushResponseContext(L, c, scratch, ctxFuncs)
		})
	})
}

func fmtInspectFn(i int) string {
	return "inspect_" + itoa(i)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [12]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}

func inspectReturnMatched(L *lua.LState, nRet int) bool {
	if nRet == 0 {
		return false
	}
	v := L.Get(-1)
	switch val := v.(type) {
	case lua.LBool:
		return val == lua.LTrue
	case lua.LString:
		s := stringsTrimLower(string(val))
		switch s {
		case "", "allow", "skip", "false":
			return false
		default:
			return true
		}
	case *lua.LTable:
		a := stringsTrimLower(tableStringField(val, "action"))
		switch a {
		case "", "allow", "skip":
			return false
		case "match", "log", "tag", "deny", "block":
			return true
		default:
			return true
		}
	default:
		return v != lua.LNil && v != lua.LFalse
	}
}

func stringsTrimLower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
