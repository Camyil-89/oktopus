package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyaccesslog/domain"
	"oktopus/internal/db/proxyaccesslog/extra"
	"oktopus/internal/db/proxyaccesslog/repository"
)

var (
	ErrAccessLogNotFound          = errors.New("access log not found")
	ErrAccessLogSuspiciousNotManual = errors.New("access log suspicious mark is not manual")
)

// SetSuspicious — ручная пометка / снятие (только manual:true в extra.inspect_suspicious).
func (s *Service) SetSuspicious(ctx context.Context, id uuid.UUID, mark bool) (domain.Entry, error) {
	meta, err := s.repo.GetLogMeta(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Entry{}, ErrAccessLogNotFound
		}
		return domain.Entry{}, err
	}
	kv, err := s.repo.ListKVForLog(ctx, id)
	if err != nil {
		return domain.Entry{}, err
	}
	cur := extra.InspectSuspiciousFromKV(kv)

	if mark {
		if extra.InspectSuspiciousActive(cur) && !extra.InspectSuspiciousManual(cur) {
			return s.getEntryByID(ctx, id)
		}
		raw, err := json.Marshal(map[string]any{
			"detect": true,
			"manual": true,
		})
		if err != nil {
			return domain.Entry{}, fmt.Errorf("marshal inspect_suspicious: %w", err)
		}
		if err := s.repo.ReplaceInspectSuspiciousKV(ctx, id, meta.CreatedAt, string(raw)); err != nil {
			return domain.Entry{}, err
		}
		if err := s.repo.SetPolicyAnomalyAttack(ctx, id, 1); err != nil {
			return domain.Entry{}, err
		}
		return s.getEntryByID(ctx, id)
	}

	if !extra.InspectSuspiciousManual(cur) {
		return domain.Entry{}, ErrAccessLogSuspiciousNotManual
	}
	if err := s.repo.DeleteInspectSuspiciousKV(ctx, id); err != nil {
		return domain.Entry{}, err
	}
	kv = extra.WithoutInspectSuspiciousKV(kv)
	attack := extra.PolicyAnomalyAttackFromKV(kv)
	if err := s.repo.SetPolicyAnomalyAttack(ctx, id, attack); err != nil {
		return domain.Entry{}, err
	}
	return s.getEntryByID(ctx, id)
}

func (s *Service) getEntryByID(ctx context.Context, id uuid.UUID) (domain.Entry, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Entry{}, ErrAccessLogNotFound
		}
		return domain.Entry{}, err
	}
	return row, nil
}