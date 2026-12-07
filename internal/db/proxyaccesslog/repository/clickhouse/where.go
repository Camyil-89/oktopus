package clickhouse

import (
	"strings"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyaccesslog/extra"
	"oktopus/internal/db/proxyaccesslog/repository"
	"oktopus/internal/proxy/observe/policyanomaly"
)

func listWhere(f repository.ListFilter) (string, []any) {
	parts := []string{"1 = 1"}
	args := []any{}

	addILIKE := func(col, val string) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		parts = append(parts, col+" ILIKE ?")
		args = append(args, "%"+val+"%")
	}

	addILIKE("user_name", f.User)
	addILIKE("source_address", f.Source)
	addILIKE("destination_address", f.Destination)
	addILIKE("full_url", f.URL)

	if f.SearchOnly {
		parts = append(parts, "search_engine != ''")
	}

	segment := strings.TrimSpace(f.Segment)
	if segment == "" && strings.TrimSpace(f.ErrorKind) == "any" {
		segment = repository.SegmentErrors
	}

	errPred := accessLogErrorPredicate()

	switch segment {
	case repository.SegmentTraffic:
		parts = append(parts, "NOT ("+errPred+")")
		parts = append(parts, "policy_anomaly_attack = 0")
	case repository.SegmentAttacks:
		attackPred, attackArgs := listAttackPredicate(f.AttackKinds, f.PolicyAnomalyQ)
		parts = append(parts, attackPred)
		args = append(args, attackArgs...)
		if f.UnviewedOnly {
			parts = append(parts, "viewed = 0")
		}
	case repository.SegmentErrors:
		parts = append(parts, errPred)
	}

	if f.From != nil {
		parts = append(parts, "created_at >= ?")
		args = append(args, f.From.UTC())
	}
	if f.To != nil {
		parts = append(parts, "created_at <= ?")
		args = append(args, f.To.UTC())
	}
	if len(f.Actions) > 0 {
		parts = append(parts, uuidInClause("action", len(f.Actions)))
		for _, a := range f.Actions {
			args = append(args, a)
		}
	}
	if len(f.InstanceIDs) > 0 {
		parts = append(parts, uuidInClause("instance_id", len(f.InstanceIDs)))
		for _, id := range f.InstanceIDs {
			args = append(args, id)
		}
	}
	if id := strings.TrimSpace(f.ID); id != "" {
		parsed, err := uuid.Parse(id)
		if err == nil {
			parts = append(parts, "id = ?")
			args = append(args, parsed)
		}
	}
	if ref := strings.TrimSpace(f.DecisionRuleRef); ref != "" {
		parts = append(parts, "decision_rule_ref ILIKE ?")
		args = append(args, "%"+ref+"%")
	}
	if len(f.InspectRuleIDs) > 0 {
		parts = append(parts, uuidInClause("inspect_rule_id", len(f.InspectRuleIDs)))
		for _, id := range f.InspectRuleIDs {
			args = append(args, id)
		}
	}

	return strings.Join(parts, " AND "), args
}

func uuidInClause(column string, n int) string {
	if n <= 0 {
		return "1 = 0"
	}
	placeholders := make([]string, n)
	for i := range placeholders {
		placeholders[i] = "?"
	}
	return column + " IN (" + strings.Join(placeholders, ", ") + ")"
}

func accessLogErrorPredicate() string {
	return `(
		length(trimBoth(inspect_error)) > 0
		OR decision_rule_ref IN ('system_auth_fail', 'system_inspect_error', 'system_gateway_error')
		OR coalesce(denied_by, '') = 'gateway'
	)`
}

// listAttackPredicate — вкладка «Атаки»: колонка policy_anomaly_attack или поиск по JSON в KV.
func listAttackPredicate(kinds []string, contains string) (string, []any) {
	kinds = trimNonEmpty(kinds)
	contains = strings.TrimSpace(contains)
	if len(kinds) == 0 && contains == "" {
		return "policy_anomaly_attack = 1", nil
	}
	return policyAnomalyKVPredicate(kinds, contains)
}

func trimNonEmpty(vals []string) []string {
	if len(vals) == 0 {
		return nil
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func policyAnomalyKVPredicate(kinds []string, contains string) (string, []any) {
	sub := []string{
		"inspect_rule_id = ?",
		"field_key = 'policy_anomaly'",
		"positionCaseInsensitive(field_value, ?) > 0",
	}
	args := []any{extra.PolicyAnomalyKVRuleID, policyanomaly.CHSearchDetectTrue}
	if len(kinds) > 0 {
		kindParts := make([]string, len(kinds))
		for i, kind := range kinds {
			kindParts[i] = "positionCaseInsensitive(field_value, ?) > 0"
			args = append(args, policyanomaly.CHSearchKindDetected(kind))
		}
		sub = append(sub, "("+strings.Join(kindParts, " OR ")+")")
	}
	if contains != "" {
		sub = append(sub, "field_value ILIKE ?")
		args = append(args, "%"+contains+"%")
	}
	sql := "id IN (SELECT log_id FROM proxy_access_log_inspect_kv WHERE " + strings.Join(sub, " AND ") + ")"
	return sql, args
}
