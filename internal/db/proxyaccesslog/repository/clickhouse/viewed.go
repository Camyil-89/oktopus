package clickhouse

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyaccesslog/repository"
)

func listOrderBy(f repository.ListFilter) string {
	if strings.TrimSpace(f.Segment) == repository.SegmentAttacks {
		return " ORDER BY viewed ASC, created_at DESC, id DESC"
	}
	return " ORDER BY created_at DESC, id DESC"
}

func (r *Repository) SetViewed(ctx context.Context, logID uuid.UUID, viewed bool) error {
	v := uint8(0)
	if viewed {
		v = 1
	}
	if err := r.conn.Exec(ctx,
		`ALTER TABLE proxy_access_log UPDATE viewed = ? WHERE id = ?`,
		v, logID,
	); err != nil {
		return fmt.Errorf("set viewed: %w", err)
	}
	return nil
}

func (r *Repository) SetViewedBatch(ctx context.Context, logIDs []uuid.UUID, viewed bool) error {
	for _, id := range logIDs {
		if err := r.SetViewed(ctx, id, viewed); err != nil {
			return err
		}
	}
	return nil
}