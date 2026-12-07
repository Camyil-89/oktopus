package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyaccesslog/domain"
	"oktopus/internal/db/proxyaccesslog/extra"
)

type ListFilter struct {
	InstanceIDs []uuid.UUID // пусто — все инстансы
	ID          string      // UUID записи журнала
	User        string
	Source      string
	Destination string
	URL         string
	SearchOnly  bool
	// ErrorKind: "" — не фильтровать; any — только ошибки (legacy, см. Segment).
	ErrorKind string
	// Segment: traffic | attacks | errors (пусто — без сегмента, кроме legacy error_kind).
	Segment string
	// AttackKinds — kind в policy_anomaly (OR), например host_sni_mismatch.
	AttackKinds []string
	// PolicyAnomalyQ — ILIKE по JSON policy_anomaly в KV.
	PolicyAnomalyQ  string
	From            *time.Time
	To              *time.Time
	Actions         []uint8 // 0 deny, 1 allow (пусто — любое)
	DecisionRuleRef string
	InspectRuleIDs []uuid.UUID
	UnviewedOnly   bool
}

type Page struct {
	Items []domain.Entry
	Total int64
	Page  int
	Size  int
}

type LogMeta struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

type Repository interface {
	InsertBatch(ctx context.Context, entries []domain.Entry) error
	List(ctx context.Context, f ListFilter, page, pageSize int) (Page, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Entry, error)
	GetLogMeta(ctx context.Context, id uuid.UUID) (LogMeta, error)
	ListKVForLog(ctx context.Context, logID uuid.UUID) ([]extra.KVRow, error)
	ReplaceInspectSuspiciousKV(ctx context.Context, logID uuid.UUID, createdAt time.Time, value string) error
	DeleteInspectSuspiciousKV(ctx context.Context, logID uuid.UUID) error
	SetPolicyAnomalyAttack(ctx context.Context, logID uuid.UUID, attack uint8) error
	// suspicious: false — обычные записи; true — policy_anomaly / инспекция «подозрительное».
	DeleteBefore(ctx context.Context, before time.Time, suspicious bool) error
	DeleteBetween(ctx context.Context, from, to time.Time) (int64, error)
	SetViewed(ctx context.Context, logID uuid.UUID, viewed bool) error
	SetViewedBatch(ctx context.Context, logIDs []uuid.UUID, viewed bool) error
	RunWidgetQuery(
		ctx context.Context,
		from, to time.Time,
		f ReportFilters,
		q WidgetQuery,
		widgetType string,
	) (WidgetAnalyticsResult, error)
}
