package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"oktopus/internal/db/proxyinspect/domain"
	"oktopus/internal/db/proxyinspect/repository"
	"oktopus/internal/id"
	"oktopus/internal/proxy/inspect"
)

type Reloader interface {
	ReloadProxy(ctx context.Context) error
}

const (
	CompileIdle     = "idle"
	CompileBuilding = "building"
	CompileReady    = "ready"
	CompileError    = "error"

	publishRetryInterval   = 3 * time.Second
	proxyReloadMinInterval = 5 * time.Second
)

type CompileStatusDTO struct {
	BuildStatus      string `json:"build_status"`
	BuildError       string `json:"build_error,omitempty"`
	BuildStartedAt   string `json:"build_started_at,omitempty"`
	BuildFinishedAt  string `json:"build_finished_at,omitempty"`
	ConfigRevision   string `json:"config_revision"`
	ActiveRevision   string `json:"active_revision"`
	RulesInSync      bool   `json:"rules_in_sync"`
	ActiveRules      int    `json:"active_rules"`
	EnabledRulesInDB int    `json:"enabled_rules_in_db"`
}

type Service struct {
	repo        repository.RulesRepository
	reloader    Reloader
	runtimes    sync.Map
	publishWake chan uuid.UUID
	reloadMu    sync.Mutex
	lastReload  time.Time
}

func New(repo repository.RulesRepository) *Service {
	s := &Service{
		repo:        repo,
		publishWake: make(chan uuid.UUID, 64),
	}
	go s.runPublisher()
	return s
}

func (s *Service) BindReloader(r Reloader) {
	s.reloader = r
}

func (s *Service) BootstrapCompile(ctx context.Context) error {
	ids, err := s.repo.ListInstanceIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.BootstrapInstance(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ListSummary(ctx context.Context, instanceID uuid.UUID) ([]domain.RuleSummary, error) {
	return s.repo.ListSummaryByInstance(ctx, instanceID)
}

func (s *Service) List(ctx context.Context, instanceID uuid.UUID) ([]domain.Rule, error) {
	return s.repo.ListByInstance(ctx, instanceID)
}

func (s *Service) GetRule(ctx context.Context, ruleID uuid.UUID) (domain.Rule, error) {
	return s.repo.GetByID(ctx, ruleID)
}

func (s *Service) CompileStatus(ctx context.Context, instanceID uuid.UUID) (CompileStatusDTO, error) {
	rules, err := s.repo.ListByInstance(ctx, instanceID)
	if err != nil {
		return CompileStatusDTO{}, err
	}
	enabled := 0
	for _, r := range rules {
		if r.Enabled {
			enabled++
		}
	}
	return s.runtimeFor(instanceID).status(enabled), nil
}

// ValidateScript проверяет Lua без сохранения.
func (s *Service) ValidateScript(_ context.Context, script string) error {
	return inspect.ValidateScript(script)
}

type SyncRuleInput struct {
	ID             *string
	Name           string
	Script         *string
	RuleType       string
	Action         int16
	Enabled        bool
	MarkSuspicious bool
	SortOrder      int
}

func (s *Service) SyncAndPublish(ctx context.Context, instanceID uuid.UUID, inputs []SyncRuleInput) ([]domain.RuleSummary, error) {
	existing, err := s.repo.ListByInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	existingScripts := make(map[uuid.UUID]string, len(existing))
	for _, r := range existing {
		existingScripts[r.ID] = r.Script
	}
	rules, err := normalizeSyncInputs(instanceID, inputs, existingScripts)
	if err != nil {
		return nil, err
	}
	if err := validateRulesCompile(rules); err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceAllForInstance(ctx, instanceID, rules); err != nil {
		return nil, err
	}
	list, err := s.repo.ListSummaryByInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	s.runtimeFor(instanceID).setConfigRevision(revisionFromRules(rules))
	s.requestPublishInstance(instanceID)
	return list, nil
}

func normalizeSyncInputs(instanceID uuid.UUID, inputs []SyncRuleInput, existingScripts map[uuid.UUID]string) ([]domain.Rule, error) {
	out := make([]domain.Rule, 0, len(inputs))
	for i, in := range inputs {
		name := strings.TrimSpace(in.Name)
		if name == "" {
			return nil, fmt.Errorf("rule %d: name required", i+1)
		}
		var ruleID uuid.UUID
		if in.ID != nil && strings.TrimSpace(*in.ID) != "" {
			parsed, err := uuid.Parse(strings.TrimSpace(*in.ID))
			if err != nil {
				return nil, fmt.Errorf("rule %q: invalid id", name)
			}
			ruleID = parsed
		} else {
			ruleID = id.MustNew()
		}
		script := ""
		if in.Script != nil {
			script = *in.Script
		} else if prev, ok := existingScripts[ruleID]; ok {
			script = prev
		}
		if strings.TrimSpace(script) == "" {
			return nil, fmt.Errorf("rule %q: script required", name)
		}
		action := in.Action
		if action != domain.ActionDenyOnMatch && action != domain.ActionAllowOnMatch {
			return nil, fmt.Errorf("rule %q: invalid action", name)
		}
		out = append(out, domain.Rule{
			ID:             ruleID,
			InstanceID:     instanceID,
			Name:           name,
			Script:         script,
			RuleType:       domain.NormalizeRuleType(in.RuleType),
			Action:         action,
			Enabled:        in.Enabled,
			MarkSuspicious: in.MarkSuspicious,
			SortOrder:      in.SortOrder,
		})
	}
	return out, nil
}

func validateRulesCompile(rules []domain.Rule) error {
	for _, ruleType := range []string{domain.RuleTypeRequest, domain.RuleTypeResponse} {
		if err := validateRulesCompileForType(rules, ruleType); err != nil {
			return err
		}
	}
	return nil
}

func validateRulesCompileForType(rules []domain.Rule, ruleType string) error {
	inputs := ruleInputsForType(rules, ruleType, false)
	if len(inputs) == 0 {
		return nil
	}
	_, err := inspect.BuildProgram(inputs)
	return err
}

func ruleInputsForType(rules []domain.Rule, ruleType string, enabledOnly bool) []inspect.RuleInput {
	var inputs []inspect.RuleInput
	for _, r := range rules {
		if domain.NormalizeRuleType(r.RuleType) != ruleType {
			continue
		}
		if enabledOnly && !r.Enabled {
			continue
		}
		inputs = append(inputs, inspect.RuleInput{
			ID:             r.ID,
			Name:           r.Name,
			Action:         r.Action,
			Script:         r.Script,
			MarkSuspicious: r.MarkSuspicious,
		})
	}
	return inputs
}

func compileRunners(rules []domain.Rule) (*inspect.Runners, error) {
	reqProg, err := inspect.BuildProgram(ruleInputsForType(rules, domain.RuleTypeRequest, true))
	if err != nil {
		return nil, err
	}
	respProg, err := inspect.BuildProgram(ruleInputsForType(rules, domain.RuleTypeResponse, true))
	if err != nil {
		return nil, err
	}
	return inspect.NewRunners(reqProg, respProg), nil
}

func revisionFromRules(rules []domain.Rule) string {
	h := sha256.New()
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		h.Write([]byte(domain.NormalizeRuleType(r.RuleType)))
		h.Write([]byte{0})
		h.Write([]byte(r.Name))
		h.Write([]byte{0})
		h.Write([]byte(r.Script))
		h.Write([]byte{0})
		h.Write([]byte{byte(r.Action)})
		h.Write([]byte{0})
		var sortBuf [4]byte
		sortBuf[0] = byte(r.SortOrder >> 24)
		sortBuf[1] = byte(r.SortOrder >> 16)
		sortBuf[2] = byte(r.SortOrder >> 8)
		sortBuf[3] = byte(r.SortOrder)
		h.Write(sortBuf[:])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Service) runPublisher() {
	for instanceID := range s.publishWake {
		for {
			err := s.attemptPublish(instanceID)
			rt := s.runtimeFor(instanceID)
			if err == nil && rt.getConfigRevision() == rt.getActiveRevision() {
				break
			}
			time.Sleep(publishRetryInterval)
		}
	}
}

func (s *Service) attemptPublish(instanceID uuid.UUID) error {
	ctx := context.Background()
	rt := s.runtimeFor(instanceID)
	prevRev := rt.getActiveRevision()
	rt.beginBuild()
	rules, err := s.repo.ListByInstance(ctx, instanceID)
	if err != nil {
		rt.finishBuild(nil, "", err)
		return err
	}
	rev := revisionFromRules(rules)
	runners, err := compileRunners(rules)
	if err != nil {
		rt.finishBuild(nil, rev, err)
		return err
	}
	rt.finishBuild(runners, rev, nil)
	if rev == prevRev {
		return nil
	}
	return s.reloadProxyThrottled(ctx)
}

func (s *Service) reloadProxyThrottled(ctx context.Context) error {
	if s.reloader == nil {
		return nil
	}
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if wait := proxyReloadMinInterval - time.Since(s.lastReload); wait > 0 {
		time.Sleep(wait)
	}
	if err := s.reloader.ReloadProxy(ctx); err != nil {
		return err
	}
	s.lastReload = time.Now()
	return nil
}
