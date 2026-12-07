package extra

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"oktopus/internal/proxy/observe/policyanomaly"
)

// InspectSuspiciousKVRuleID — синтетический inspect_rule_id для KV inspect_suspicious.
var InspectSuspiciousKVRuleID = uuid.MustParse("00000000-0000-4000-8000-000000000002")

// InspectSuspiciousPayload — extra.inspect_suspicious в API.
type InspectSuspiciousPayload struct {
	Detect   bool
	Manual   bool
	RuleID   string
	RuleName string
}

func InspectSuspiciousFromKV(kv []KVRow) *InspectSuspiciousPayload {
	for _, row := range kv {
		if row.InspectRuleID != InspectSuspiciousKVRuleID || row.FieldKey != "inspect_suspicious" {
			continue
		}
		return decodeInspectSuspicious(row.FieldValue)
	}
	return nil
}

func InspectSuspiciousActive(p *InspectSuspiciousPayload) bool {
	if p == nil {
		return false
	}
	return p.Detect
}

func InspectSuspiciousManual(p *InspectSuspiciousPayload) bool {
	if p == nil {
		return false
	}
	return p.Manual
}

func WithoutInspectSuspiciousKV(kv []KVRow) []KVRow {
	if len(kv) == 0 {
		return kv
	}
	out := make([]KVRow, 0, len(kv))
	for _, row := range kv {
		if row.InspectRuleID == InspectSuspiciousKVRuleID && row.FieldKey == "inspect_suspicious" {
			continue
		}
		out = append(out, row)
	}
	return out
}

func PolicyAnomalyAttackFromKV(kv []KVRow) uint8 {
	for _, row := range kv {
		if row.InspectRuleID != PolicyAnomalyKVRuleID || row.FieldKey != "policy_anomaly" {
			continue
		}
		if strings.Contains(row.FieldValue, policyanomaly.CHSearchDetectTrue) {
			return 1
		}
	}
	if p := InspectSuspiciousFromKV(kv); InspectSuspiciousActive(p) {
		return 1
	}
	return 0
}

func decodeInspectSuspicious(raw string) *InspectSuspiciousPayload {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return &InspectSuspiciousPayload{Detect: true}
	}
	out := &InspectSuspiciousPayload{Detect: true}
	if v, ok := m["detect"]; ok {
		var b bool
		if json.Unmarshal(v, &b) == nil {
			out.Detect = b
		}
	}
	if v, ok := m["manual"]; ok {
		var b bool
		if json.Unmarshal(v, &b) == nil {
			out.Manual = b
		}
	}
	if v, ok := m["rule_id"]; ok {
		out.RuleID = jsonString(v)
	}
	if v, ok := m["rule_name"]; ok {
		out.RuleName = jsonString(v)
	}
	return out
}