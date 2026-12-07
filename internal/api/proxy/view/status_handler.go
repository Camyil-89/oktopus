package view

import (
	"net/http"

	"github.com/google/uuid"

	authmw "oktopus/internal/api/auth/middleware"
	"oktopus/internal/api/platform/response"
	proxyaclservice "oktopus/internal/db/proxyacl/service"
	proxyinstancesservice "oktopus/internal/db/proxyinstances/service"
	"oktopus/internal/db/proxyaccesslog/extra"
	"oktopus/internal/db/proxyaccesslog/repository"
	proxyaccesslogservice "oktopus/internal/db/proxyaccesslog/service"
	"oktopus/internal/proxy/metrics"
	"oktopus/internal/proxy/server"
	"oktopus/internal/startup"
)

type FleetStatusProvider interface {
	InstanceStatuses() []server.InstanceStatus
	AggregateTraffic() metrics.Snapshot
	ProxyActive() bool
}

type StatusHandler struct {
	instances *proxyinstancesservice.Service
	acl       *proxyaclservice.Service
	logs      *proxyaccesslogservice.Service
	fleet     FleetStatusProvider
	auth      *authmw.Guard
}

func NewStatusHandler(
	instances *proxyinstancesservice.Service,
	acl *proxyaclservice.Service,
	fleet FleetStatusProvider,
	logs *proxyaccesslogservice.Service,
	auth *authmw.Guard,
) *StatusHandler {
	return &StatusHandler{instances: instances, acl: acl, logs: logs, fleet: fleet, auth: auth}
}

func (h *StatusHandler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	fleetByID := map[uuid.UUID]server.InstanceStatus{}
	var instances []instanceStatusDTO
	aggregate := metrics.Snapshot{}
	active := false
	if h.fleet != nil {
		for _, st := range h.fleet.InstanceStatuses() {
			fleetByID[st.InstanceID] = st
		}
		aggregate = h.fleet.AggregateTraffic()
		active = h.fleet.ProxyActive()
	}
	dbList, err := h.instances.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "load instances failed")
		return
	}
	for _, inst := range dbList {
		st := fleetByID[inst.ID]
		aclSt, _ := h.acl.CompileStatus(r.Context(), inst.ID)
		startErr := st.LastStartError
		if st.Active {
			startErr = ""
		}
		listen := inst.Listen
		if st.Listen != "" {
			listen = st.Listen
		}
		instances = append(instances, instanceStatusDTO{
			ID:              inst.ID.String(),
			Listen:          listen,
			Active:          st.Active,
			ProxyStartError: startErr,
			ACL:             aclSt,
			Traffic:         st.Traffic,
		})
	}
	resp := proxyStatusResponse{
		ProxyActive: active,
		Traffic:     aggregate,
		Instances:   instances,
		Startup:     startup.Timings(),
	}
	if counts := h.suspiciousAccessLogCounts(r); counts != nil {
		resp.AccessLogSuspicious = counts
	}
	response.JSON(w, http.StatusOK, resp)
}

const statusSuspiciousProbePageSize = 100

func (h *StatusHandler) suspiciousAccessLogCounts(r *http.Request) *accessLogSuspiciousCountsDTO {
	if h.logs == nil {
		return nil
	}
	pageData, err := h.logs.List(r.Context(), repository.ListFilter{
		Segment: repository.SegmentAttacks,
	}, 1, statusSuspiciousProbePageSize)
	if err != nil {
		return nil
	}
	out := &accessLogSuspiciousCountsDTO{
		Total:     pageData.Total,
		Instances: make(map[string]int),
	}
	for _, row := range pageData.Items {
		if row.Viewed != 0 {
			continue
		}
		if !extra.EntryHasDetectedSignals(row.Extra) {
			continue
		}
		out.Signals++
		inst := row.InstanceID.String()
		out.Instances[inst]++
	}
	return out
}

func (h *StatusHandler) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return h.auth.Require(next)
}

type instanceStatusDTO struct {
	ID              string                           `json:"id"`
	Listen          string                           `json:"listen"`
	Active          bool                             `json:"active"`
	ProxyStartError string                           `json:"proxy_start_error,omitempty"`
	ACL             proxyaclservice.CompileStatusDTO `json:"acl"`
	Traffic         metrics.Snapshot                 `json:"traffic"`
}

type accessLogSuspiciousCountsDTO struct {
	Total     int64          `json:"total"`
	Signals   int            `json:"signals"`
	Instances map[string]int `json:"instances"`
}

type proxyStatusResponse struct {
	ProxyActive         bool                          `json:"proxy_active"`
	Traffic             metrics.Snapshot              `json:"traffic"`
	Instances           []instanceStatusDTO           `json:"instances"`
	Startup             startup.TimingsDTO            `json:"startup"`
	AccessLogSuspicious *accessLogSuspiciousCountsDTO `json:"access_log_suspicious,omitempty"`
}
