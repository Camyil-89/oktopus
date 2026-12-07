package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	authmw "oktopus/internal/api/auth/middleware"
	"oktopus/internal/api/platform/response"
	"oktopus/internal/apperr"
	"oktopus/internal/db/proxyaccesslog/domain"
	"oktopus/internal/db/proxyaccesslog/repository"
	"oktopus/internal/proxy/observe"
	proxyaccesslogservice "oktopus/internal/db/proxyaccesslog/service"
)

type AccessLogHandler struct {
	logs *proxyaccesslogservice.Service
	auth *authmw.Guard
}

func NewAccessLogHandler(logs *proxyaccesslogservice.Service, auth *authmw.Guard) *AccessLogHandler {
	return &AccessLogHandler{logs: logs, auth: auth}
}

func (h *AccessLogHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	filter := repository.ListFilter{
		ID:              strings.TrimSpace(r.URL.Query().Get("id")),
		User:            strings.TrimSpace(r.URL.Query().Get("user")),
		Source:          strings.TrimSpace(r.URL.Query().Get("source")),
		Destination:     strings.TrimSpace(r.URL.Query().Get("destination")),
		URL:             strings.TrimSpace(r.URL.Query().Get("url")),
		SearchOnly:      queryBool(r.URL.Query().Get("search_only")),
		ErrorKind:       parseAccessLogErrorKind(r.URL.Query().Get("error_kind")),
		Segment:         strings.TrimSpace(r.URL.Query().Get("segment")),
		PolicyAnomalyQ:  strings.TrimSpace(r.URL.Query().Get("policy_anomaly_q")),
		DecisionRuleRef: strings.TrimSpace(r.URL.Query().Get("decision_rule_ref")),
		UnviewedOnly:    queryBool(r.URL.Query().Get("unviewed_only")),
	}
	if !repository.ValidAccessLogSegment(filter.Segment) {
		response.Error(w, http.StatusBadRequest, "invalid segment")
		return
	}
	for _, raw := range queryStringList(r.URL.Query(), "attack_kind") {
		kind, err := parseAccessLogAttackKind(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid attack_kind")
			return
		}
		if kind != "" {
			filter.AttackKinds = append(filter.AttackKinds, kind)
		}
	}
	if filter.ID != "" {
		if _, err := uuid.Parse(filter.ID); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid id")
			return
		}
	}
	for _, raw := range queryStringList(r.URL.Query(), "action") {
		action, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
		if err != nil || (action != 0 && action != 1) {
			response.Error(w, http.StatusBadRequest, "invalid action")
			return
		}
		filter.Actions = append(filter.Actions, uint8(action))
	}
	for _, raw := range queryStringList(r.URL.Query(), "inspect_rule_id") {
		parsed, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid inspect_rule_id")
			return
		}
		filter.InspectRuleIDs = append(filter.InspectRuleIDs, parsed)
	}
	for _, raw := range queryStringList(r.URL.Query(), "instance_id") {
		parsed, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid instance_id")
			return
		}
		filter.InstanceIDs = append(filter.InstanceIDs, parsed)
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("from")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid from")
			return
		}
		filter.From = &t
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("to")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid to")
			return
		}
		filter.To = &t
	}
	pageData, err := h.logs.List(r.Context(), filter, page, pageSize)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "list access log failed")
		return
	}

	results := make([]accessLogRowResponse, 0, len(pageData.Items))
	for _, row := range pageData.Items {
		results = append(results, toAccessLogRow(row))
	}

	response.JSON(w, http.StatusOK, accessLogListResponse{
		Count:    pageData.Total,
		Page:     pageData.Page,
		PageSize: pageData.Size,
		Results:  results,
	})
}

func (h *AccessLogHandler) DeleteByPeriod(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var body deleteByPeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	from, err := time.Parse(time.RFC3339, strings.TrimSpace(body.From))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid from")
		return
	}
	to, err := time.Parse(time.RFC3339, strings.TrimSpace(body.To))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid to")
		return
	}

	deleted, err := h.logs.DeleteBetween(r.Context(), from, to)
	if err != nil {
		if strings.Contains(err.Error(), "period") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "delete access log failed")
		return
	}

	response.JSON(w, http.StatusOK, deleteByPeriodResponse{Deleted: deleted})
}

func (h *AccessLogHandler) SetSuspicious(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, string(apperr.MethodNotAllowed))
		return
	}
	var body setSuspiciousRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, string(apperr.InvalidJSON))
		return
	}
	id, err := uuid.Parse(strings.TrimSpace(body.ID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, string(apperr.AccessLogInvalidID))
		return
	}
	updated, err := h.logs.SetSuspicious(r.Context(), id, body.Suspicious)
	if err != nil {
		switch {
		case errors.Is(err, proxyaccesslogservice.ErrAccessLogNotFound):
			response.Error(w, http.StatusNotFound, string(apperr.AccessLogNotFound))
		case errors.Is(err, proxyaccesslogservice.ErrAccessLogSuspiciousNotManual):
			response.Error(w, http.StatusBadRequest, string(apperr.AccessLogSuspiciousNotManual))
		default:
			response.Error(w, http.StatusInternalServerError, string(apperr.AccessLogUpdateFailed))
		}
		return
	}
	response.JSON(w, http.StatusOK, toAccessLogRow(updated))
}

func (h *AccessLogHandler) SetViewed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, string(apperr.MethodNotAllowed))
		return
	}
	var body setViewedRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, string(apperr.InvalidJSON))
		return
	}
	if body.AllUnviewedSignals {
		if !body.Viewed {
			response.Error(w, http.StatusBadRequest, "all_unviewed_signals requires viewed=true")
			return
		}
		var instanceID *uuid.UUID
		if raw := strings.TrimSpace(body.InstanceID); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				response.Error(w, http.StatusBadRequest, "invalid instance_id")
				return
			}
			instanceID = &parsed
		}
		n, err := h.logs.MarkAllUnviewedSignals(r.Context(), instanceID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, string(apperr.AccessLogUpdateFailed))
			return
		}
		response.JSON(w, http.StatusOK, setViewedBatchResponse{Updated: n})
		return
	}
	if len(body.IDs) > 0 {
		ids := make([]uuid.UUID, 0, len(body.IDs))
		for _, raw := range body.IDs {
			parsed, err := uuid.Parse(strings.TrimSpace(raw))
			if err != nil {
				response.Error(w, http.StatusBadRequest, string(apperr.AccessLogInvalidID))
				return
			}
			ids = append(ids, parsed)
		}
		if err := h.logs.SetViewedBatch(r.Context(), ids, body.Viewed); err != nil {
			response.Error(w, http.StatusInternalServerError, string(apperr.AccessLogUpdateFailed))
			return
		}
		response.JSON(w, http.StatusOK, setViewedBatchResponse{Updated: len(ids)})
		return
	}
	id, err := uuid.Parse(strings.TrimSpace(body.ID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, string(apperr.AccessLogInvalidID))
		return
	}
	updated, err := h.logs.SetViewed(r.Context(), id, body.Viewed)
	if err != nil {
		switch {
		case errors.Is(err, proxyaccesslogservice.ErrAccessLogNotFound):
			response.Error(w, http.StatusNotFound, string(apperr.AccessLogNotFound))
		default:
			response.Error(w, http.StatusInternalServerError, string(apperr.AccessLogUpdateFailed))
		}
		return
	}
	response.JSON(w, http.StatusOK, toAccessLogRow(updated))
}

func queryBool(raw string) bool {
	raw = strings.TrimSpace(strings.ToLower(raw))
	return raw == "1" || raw == "true" || raw == "yes"
}

func queryStringList(q url.Values, key string) []string {
	vals := q[key]
	if len(vals) == 0 {
		return nil
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func parseAccessLogErrorKind(raw string) string {
	if strings.TrimSpace(strings.ToLower(raw)) == "any" {
		return "any"
	}
	return ""
}

func parseAccessLogAttackKind(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if raw == observe.PolicyAnomalyHostSNIMismatch {
		return raw, nil
	}
	if len(raw) > 64 {
		return "", fmt.Errorf("too long")
	}
	for _, c := range raw {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return "", fmt.Errorf("bad char")
	}
	return raw, nil
}

func (h *AccessLogHandler) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return h.auth.Require(next)
}

type deleteByPeriodRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type deleteByPeriodResponse struct {
	Deleted int64 `json:"deleted"`
}

type setSuspiciousRequest struct {
	ID          string `json:"id"`
	Suspicious  bool   `json:"suspicious"`
}

type setViewedRequest struct {
	ID                   string   `json:"id"`
	IDs                  []string `json:"ids"`
	Viewed               bool     `json:"viewed"`
	AllUnviewedSignals   bool     `json:"all_unviewed_signals"`
	InstanceID           string   `json:"instance_id"`
}

type setViewedBatchResponse struct {
	Updated int `json:"updated"`
}

type accessLogListResponse struct {
	Count    int64                  `json:"count"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	Results  []accessLogRowResponse `json:"results"`
}

type accessLogRowResponse struct {
	ID                 string          `json:"id"`
	InstanceID         string          `json:"instance_id"`
	CreatedAt          string          `json:"created_at"`
	SourceAddress      string          `json:"source_address"`
	DestinationAddress string          `json:"destination_address"`
	User               *string         `json:"user"`
	DecideDurationUs   int64           `json:"decide_duration_us"`
	FullURL            string          `json:"full_url"`
	Action             int16           `json:"action"`
	InspectRuleID      *string         `json:"inspect_rule_id"`
	DeniedBy           *string         `json:"denied_by"`
	DecisionRuleRef    string          `json:"decision_rule_ref,omitempty"`
	Viewed             bool            `json:"viewed"`
	Extra              json.RawMessage `json:"extra"`
}

func toAccessLogRow(row domain.Entry) accessLogRowResponse {
	extra := row.Extra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	var inspectRuleID *string
	if row.InspectRuleID != nil {
		s := row.InspectRuleID.String()
		inspectRuleID = &s
	}
	var deniedBy *string
	if row.DeniedBy != nil && *row.DeniedBy != "" {
		deniedBy = row.DeniedBy
	}
	return accessLogRowResponse{
		ID:                 row.ID.String(),
		InstanceID:         row.InstanceID.String(),
		CreatedAt:          row.CreatedAt.UTC().Format(time.RFC3339),
		SourceAddress:      row.SourceAddress,
		DestinationAddress: row.DestinationAddress,
		User:               row.UserName,
		DecideDurationUs:   row.DecideDurationUs,
		FullURL:            row.FullURL,
		Action:             row.Action,
		InspectRuleID:      inspectRuleID,
		DeniedBy:           deniedBy,
		DecisionRuleRef:    row.DecisionRuleRef,
		Viewed:             row.Viewed != 0,
		Extra:              json.RawMessage(extra),
	}
}
