package acl

// usesDstRules — в политике есть acl type dst (нужен DNS enrich перед decide).
func usesDstRules(access []SquidHTTPAccess, sslVerify []SquidSSLVerify) bool {
	for _, line := range access {
		if accessLineUsesDst(line.Clauses) {
			return true
		}
	}
	for _, line := range sslVerify {
		if accessLineUsesDst(line.Clauses) {
			return true
		}
	}
	return false
}

func accessLineUsesDst(clauses []SquidAccessClause) bool {
	for _, cl := range clauses {
		if squidMatcherRuleType(cl.Matcher) == RuleDST {
			return true
		}
	}
	return false
}