package domain

import (
	"time"

	"github.com/google/uuid"
)

// Entry — строка журнала ACL.
type Entry struct {
	ID                 uuid.UUID
	InstanceID         uuid.UUID
	CreatedAt          time.Time
	SourceAddress      string
	DestinationAddress string
	UserName           *string
	DecideDurationUs   int64
	FullURL            string
	Action             int16
	InspectRuleID      *uuid.UUID
	DeniedBy           *string
	DecisionRuleRef      string // UUID или system_* — правило, определившее исход
	PolicyAnomalyAttack uint8 // 1 — AnyDetected() в policy_anomaly (вкладка «Атаки»)
	Viewed              uint8 // 1 — просмотрено в панели
	Extra               []byte
}
