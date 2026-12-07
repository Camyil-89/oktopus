package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyaccesslog/domain"
	"oktopus/internal/db/proxyaccesslog/extra"
	"oktopus/internal/db/proxyaccesslog/repository"
)

const markAllUnviewedSignalsPageSize = 500

func (s *Service) SetViewed(ctx context.Context, id uuid.UUID, viewed bool) (domain.Entry, error) {
	if _, err := s.repo.GetLogMeta(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Entry{}, ErrAccessLogNotFound
		}
		return domain.Entry{}, err
	}
	if err := s.repo.SetViewed(ctx, id, viewed); err != nil {
		return domain.Entry{}, err
	}
	return s.getEntryByID(ctx, id)
}

func (s *Service) SetViewedBatch(ctx context.Context, ids []uuid.UUID, viewed bool) error {
	if len(ids) == 0 {
		return nil
	}
	return s.repo.SetViewedBatch(ctx, ids, viewed)
}

// MarkAllUnviewedSignals — все непросмотренные записи с активными признаками (сегмент attacks), опционально по инстансу.
func (s *Service) MarkAllUnviewedSignals(ctx context.Context, instanceID *uuid.UUID) (int, error) {
	filter := repository.ListFilter{
		Segment:      repository.SegmentAttacks,
		UnviewedOnly: true,
	}
	if instanceID != nil {
		filter.InstanceIDs = []uuid.UUID{*instanceID}
	}
	var ids []uuid.UUID
	for page := 1; ; page++ {
		pageData, err := s.repo.List(ctx, filter, page, markAllUnviewedSignalsPageSize)
		if err != nil {
			return 0, err
		}
		for _, row := range pageData.Items {
			if extra.EntryHasDetectedSignals(row.Extra) {
				ids = append(ids, row.ID)
			}
		}
		if len(pageData.Items) < markAllUnviewedSignalsPageSize {
			break
		}
	}
	const chunk = 200
	updated := 0
	for i := 0; i < len(ids); i += chunk {
		end := i + chunk
		if end > len(ids) {
			end = len(ids)
		}
		if err := s.repo.SetViewedBatch(ctx, ids[i:end], true); err != nil {
			return updated, err
		}
		updated += end - i
	}
	return updated, nil
}