package extra

import (
	"encoding/json"

	"oktopus/internal/proxy/observe/policyanomaly"
)

// EntryHasDetectedSignals — как accessLogRowHasDetectedSignals на фронте (policy_anomaly detect / inspect_suspicious).
func EntryHasDetectedSignals(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return false
	}
	if v, ok := m["policy_anomaly"]; ok && len(v) > 0 {
		var p policyanomaly.Payload
		if json.Unmarshal(v, &p) == nil && p.AnyDetected() {
			return true
		}
	}
	if v, ok := m["inspect_suspicious"]; ok && len(v) > 0 {
		if InspectSuspiciousActive(decodeInspectSuspicious(string(v))) {
			return true
		}
	}
	return false
}