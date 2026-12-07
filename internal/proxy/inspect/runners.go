package inspect

// Runners — скомпилированные правила на исходящий запрос и на ответ origin.
type Runners struct {
	Request  *Runner
	Response *Runner
}

func NewRunners(requestProg, responseProg *Program) *Runners {
	return &Runners{
		Request:  NewRunner(requestProg),
		Response: NewRunner(responseProg),
	}
}

func EmptyRunners() *Runners {
	return NewRunners(&Program{}, &Program{})
}

func (r *Runners) RuleCount() int {
	if r == nil {
		return 0
	}
	n := 0
	if r.Request != nil {
		n += r.Request.RuleCount()
	}
	if r.Response != nil {
		n += r.Response.RuleCount()
	}
	return n
}