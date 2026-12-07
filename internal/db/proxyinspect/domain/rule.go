package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("proxy inspect rule not found")

const (
	ActionDenyOnMatch  int16 = 0
	ActionAllowOnMatch int16 = 1

	RuleTypeRequest  = "request"
	RuleTypeResponse = "response"
)

func NormalizeRuleType(s string) string {
	switch stringsTrimLower(s) {
	case RuleTypeResponse:
		return RuleTypeResponse
	default:
		return RuleTypeRequest
	}
}

func stringsTrimLower(s string) string {
	s = strings.TrimSpace(s)
	return strings.ToLower(s)
}

type RuleSummary struct {
	ID           uuid.UUID
	InstanceID   uuid.UUID
	Name         string
	RuleType     string
	Action       int16
	Enabled      bool
	MarkSuspicious bool
	SortOrder    int
	ScriptLength int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Rule struct {
	ID         uuid.UUID
	InstanceID uuid.UUID
	Name       string
	Script     string
	RuleType   string
	Action         int16
	Enabled        bool
	MarkSuspicious bool
	SortOrder      int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
