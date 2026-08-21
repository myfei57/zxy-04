package console

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"devicedeploy/internal/audit"
	"devicedeploy/internal/config"
	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/health"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

// API is the HTTP surface of the service.
type API struct {
	state *store.State
}

// NewAPI wires the console API.
func NewAPI(state *store.State) *API {
	return &API{state: state}
}

// Router builds the full HTTP route tree.
func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/healthz/detail", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{
			"devices":  DeviceCount(a.state),
			"versions": VersionCount(a.state),
			"batches":  a.state.BatchCount(),
			"tasks":    a.state.TaskCount(),
			"audit":    AuditCount(a.state),
			"status":   "ok",
		})
	})
	r.Get("/api/overview", a.overview)
	r.Get("/api/devices", a.listDevices)
	r.Get("/api/devices/counts", a.deviceCounts)
	r.Get("/api/devices/{id}", a.deviceDetail)
	r.Post("/api/devices", a.registerDevice)
	r.Post("/api/devices/{id}/suspend", a.suspendDevice)
	r.Post("/api/devices/{id}/retire", a.retireDevice)
	r.Post("/api/devices/{id}/reactivate", a.reactivateDevice)
	r.Get("/api/configs", a.listConfigs)
	r.Get("/api/configs/{version}", a.configDetail)
	r.Post("/api/configs/publish", a.publishConfig)
	r.Post("/api/configs/draft", a.draftConfig)
	r.Post("/api/configs/{version}/activate", a.activateConfig)
	r.Post("/api/configs/cleanup", a.cleanupConfigs)
	r.Get("/api/rollouts", a.listRollouts)
	r.Post("/api/rollouts", a.startRollout)
	r.Post("/api/rollouts/{id}/pause", a.pauseRollout)
	r.Post("/api/rollouts/{id}/resume", a.resumeRollout)
	r.Post("/api/rollouts/{id}/rollback", a.rollbackRollout)
	r.Post("/api/rollouts/{id}/advance", a.advanceRollout)
	r.Post("/api/rollouts/{id}/sync", a.syncRollout)
	r.Get("/api/deliveries", a.listDeliveries)
	r.Post("/api/deliveries/sweep", a.retrySweep)
	r.Post("/api/deliveries/ack", a.ackDelivery)
	r.Post("/api/deliveries/{deviceID}/deliver", a.assignDelivery)
	r.Get("/api/fleet/groups", a.listGroups)
	r.Post("/api/fleet/groups", a.createGroup)
	r.Post("/api/fleet/groups/{id}/members", a.assignMember)
	r.Get("/api/fleet/regions", a.listRegions)
	r.Post("/api/fleet/regions", a.createRegion)
	r.Post("/api/fleet/regions/{id}/ready", a.regionReady)
	r.Get("/api/health", a.listHealth)
	r.Post("/api/health/probe", a.probeHealth)
	r.Post("/api/health/sweep", a.sweepHealth)
	r.Get("/api/audit", a.listAudit)
	r.Post("/api/audit/trim", a.trimAudit)
	r.Get("/api/metrics", a.metrics)
	r.Get("/", a.index)
	r.Get("/console/devices", a.devicesPage)
	r.Get("/console/configs", a.configsPage)
	r.Get("/console/rollouts", a.rolloutsPage)
	r.Get("/console/audit", a.auditPage)
	return r
}

func (a *API) overview(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"devices":     device.Stats(a.state),
		"confirmed":   device.ConfirmedCount(a.state),
		"configs":     config.Stats(a.state),
		"effective":   config.EffectiveVersion(a.state),
		"rollouts":    rollout.Stats(a.state),
		"running":     rollout.RunningCount(a.state),
		"deliveries":  delivery.Stats(a.state),
		"ackedTasks":  delivery.AckedTaskCount(a.state),
		"fleet":       fleet.Stats(a.state),
		"health":      health.Overall(a.state),
		"auditEvents": audit.Summary(a.state),
	})
}

func (a *API) listDevices(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	prefix := r.URL.Query().Get("prefix")
	receivable := r.URL.Query().Get("receivable")
	var out []*store.Device
	if status != "" {
		out = device.ByStatus(a.state, status)
	} else if prefix != "" {
		out = device.FindByPrefix(a.state, prefix)
	} else if receivable == "1" {
		out = device.ReceivableDevices(a.state)
	} else {
		out = a.state.Devices()
	}
	writeJSON(w, out)
}

func (a *API) deviceCounts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"stats":     device.Stats(a.state),
		"confirmed": device.ConfirmedCount(a.state),
		"ratio":     device.ConfirmedRatio(a.state),
	})
}

func (a *API) deviceDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	deviceItem, ok := a.state.Device(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}
	response := map[string]any{
		"device": deviceItem,
		"acked":  delivery.AckedVersion(a.state, id),
	}
	if receipt, ok := delivery.LatestReceipt(a.state, id); ok {
		response["receipt"] = receipt
	}
	if healthStatus, ok := health.Status(a.state, id); ok {
		response["health"] = healthStatus
	}
	if task, ok := a.state.TaskForDevice(id); ok {
		response["task"] = task
	}
	writeJSON(w, response)
}

func (a *API) registerDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		GroupID  string `json:"group_id"`
		RegionID string `json:"region_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	deviceItem, err := device.Register(a.state, body.Name, body.GroupID, body.RegionID)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "device_registered", deviceItem.ID)
	writeJSON(w, deviceItem)
}

func (a *API) suspendDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := device.Suspend(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "device_suspended", id)
	writeJSON(w, map[string]string{"device_id": id, "status": "suspended"})
}

func (a *API) retireDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := device.Retire(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "device_retired", id)
	writeJSON(w, map[string]string{"device_id": id, "status": "retired"})
}

func (a *API) reactivateDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := device.Reactivate(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "device_reactivated", id)
	writeJSON(w, map[string]string{"device_id": id, "status": "active"})
}

func (a *API) listConfigs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"versions": a.state.ConfigVersions(),
		"stats":    config.Stats(a.state),
		"names":    config.PublishedNames(a.state),
		"drafts":   config.DraftCount(a.state),
		"effective": config.EffectiveVersion(a.state),
	})
}

func (a *API) configDetail(w http.ResponseWriter, r *http.Request) {
	number := parseInt(chi.URLParam(r, "version"))
	cfg, ok := config.Get(a.state, number)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "config version not found"})
		return
	}
	writeJSON(w, map[string]any{
		"config": cfg,
		"lines":  config.LineCount(cfg.Content),
		"pairs":  config.KeyValuePairs(cfg.Content),
	})
}

func (a *API) publishConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	version, err := config.PublishVersion(a.state, body.Name, body.Content)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "config_published", "version="+strconv.FormatInt(version, 10))
	writeJSON(w, map[string]int64{"version": version})
}

func (a *API) draftConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	version, err := config.CreateDraft(a.state, body.Name, body.Content)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]int64{"version": version})
}

func (a *API) activateConfig(w http.ResponseWriter, r *http.Request) {
	version := parseInt(chi.URLParam(r, "version"))
	var body struct {
		FailRegion string `json:"fail_region"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := config.Activate(a.state, version, body.FailRegion); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "config_activated", "version="+strconv.FormatInt(version, 10))
	writeJSON(w, map[string]any{"version": version, "effective": true})
}

func (a *API) cleanupConfigs(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Keep int `json:"keep"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Keep <= 0 {
		body.Keep = 5
	}
	removed := config.Cleanup(a.state, body.Keep)
	writeJSON(w, map[string]int{"removed": removed})
}

func (a *API) listRollouts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"batches": a.state.Batches(),
		"stats":   rollout.Stats(a.state),
		"paused":  rollout.PausedCount(a.state),
		"rolledBack": rollout.RolledBackCount(a.state),
	})
}

func (a *API) startRollout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		GroupID  string `json:"group_id"`
		RegionID string `json:"region_id"`
		Name     string `json:"name"`
		Content  string `json:"content"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	batch, err := rollout.Start(a.state, body.GroupID, body.Name, body.Content, body.RegionID)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "rollout_started", batch.ID+" version="+strconv.FormatInt(batch.Version, 10))
	writeJSON(w, batch)
}

func (a *API) pauseRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := rollout.Pause(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "rollout_paused", id)
	writeJSON(w, map[string]string{"batch_id": id, "status": "paused"})
}

func (a *API) resumeRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := rollout.Resume(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = audit.Record(a.state, "rollout_resumed", id)
	writeJSON(w, map[string]string{"batch_id": id, "status": "running"})
}

func (a *API) rollbackRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	target, err := rollout.Rollback(a.state, id, body.Reason)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"batch_id": id, "target": target.Version})
}

func (a *API) advanceRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := rollout.Advance(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	batch, _ := a.state.Batch(id)
	writeJSON(w, map[string]any{
		"batch_id": id,
		"status":   batch.Status,
		"progress": rollout.Progress(a.state, id),
		"completion": rollout.CompletionRatio(a.state, id),
		"unacked":  rollout.UnackedCount(a.state, id),
	})
}

func (a *API) syncRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	batch, ok := a.state.Batch(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "batch not found"})
		return
	}
	count := rollout.SyncTargets(a.state, batch)
	writeJSON(w, map[string]int{"enqueued": count})
}

func (a *API) listDeliveries(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"tasks":     a.state.Tasks(),
		"stats":     delivery.Stats(a.state),
		"attempts":  delivery.AttemptTotal(a.state),
		"failed":    delivery.FailedCount(a.state),
		"receipts":  a.state.ReceiptCount(),
	})
}

func (a *API) retrySweep(w http.ResponseWriter, _ *http.Request) {
	count := delivery.RetrySweep(a.state)
	_ = audit.Record(a.state, "delivery_retry_sweep", "tasks="+strconv.Itoa(count))
	writeJSON(w, map[string]int{"requeued": count})
}

func (a *API) ackDelivery(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID string `json:"device_id"`
		BatchID  string `json:"batch_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := delivery.Ack(a.state, body.DeviceID, body.BatchID); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"device_id": body.DeviceID, "status": "acked"})
}

func (a *API) assignDelivery(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "deviceID")
	task, ok := a.state.TaskForDevice(deviceID)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "no task for device"})
		return
	}
	assigned, ok := delivery.Assign(a.state, task.BatchID)
	if !ok {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": "batch is not running"})
		return
	}
	writeJSON(w, assigned)
}

func (a *API) listGroups(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"groups":   a.state.Groups(),
		"names":    fleet.GroupNames(a.state),
		"count":    fleet.GroupCount(a.state),
		"members":  fleet.MembershipsByGroup(a.state),
	})
}

func (a *API) createGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	group := fleet.CreateGroup(a.state, body.Name)
	_ = audit.Record(a.state, "fleet_group_created", group.ID)
	writeJSON(w, group)
}

func (a *API) assignMember(w http.ResponseWriter, r *http.Request) {
	groupID := chi.URLParam(r, "id")
	var body struct {
		DeviceID string `json:"device_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := fleet.AssignGroup(a.state, body.DeviceID, groupID); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{
		"group_id": groupID,
		"members":  fleet.Members(a.state, groupID),
	})
}

func (a *API) listRegions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"regions": a.state.Regions(),
		"stats":   fleet.RegionStats(a.state),
		"ready":   fleet.ReadyRegions(a.state),
	})
}

func (a *API) createRegion(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Ready bool   `json:"ready"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	region := fleet.CreateRegion(a.state, body.Name, body.Ready)
	_ = audit.Record(a.state, "fleet_region_created", region.ID)
	writeJSON(w, region)
}

func (a *API) regionReady(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Ready bool `json:"ready"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := fleet.SetRegionReady(a.state, id, body.Ready); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"region_id": id, "ready": body.Ready})
}

func (a *API) listHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"states":   a.state.HealthStates(),
		"overall":  health.Overall(a.state),
		"ratio":    health.HealthyRatio(a.state),
		"tracked":  health.Stats(a.state),
		"offline":  health.OfflineCount(a.state),
	})
}

func (a *API) probeHealth(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID string `json:"device_id"`
		Status   string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := health.Probe(a.state, body.DeviceID, body.Status); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"device_id": body.DeviceID, "status": body.Status})
}

func (a *API) sweepHealth(w http.ResponseWriter, r *http.Request) {
	cutoff, _ := strconv.Atoi(r.URL.Query().Get("cutoff"))
	if cutoff <= 0 {
		cutoff = 300
	}
	count := health.Sweep(a.state, cutoff)
	writeJSON(w, map[string]int{"offline": count})
}

func (a *API) listAudit(w http.ResponseWriter, r *http.Request) {
	event := r.URL.Query().Get("event")
	keyword := r.URL.Query().Get("keyword")
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	entries := a.state.Audit()
	if event != "" {
		entries = a.state.AuditByEvent(event)
	}
	if keyword != "" {
		entries = filterAudit(entries, keyword)
	}
	if n > 0 {
		entries = audit.LastN(a.state, n)
	}
	writeJSON(w, map[string]any{
		"summary":  audit.Summary(a.state),
		"entries":  entries,
		"count":    AuditCount(a.state),
		"breakdown": audit.EventBreakdown(a.state),
		"rollbackNotes": audit.DetailCount(a.state, "rollout_rolled_back"),
	})
}

func filterAudit(entries []store.AuditEntry, keyword string) []store.AuditEntry {
	out := make([]store.AuditEntry, 0)
	for _, entry := range entries {
		if len(entry.Detail) >= len(keyword) && entry.Detail[:len(keyword)] == keyword {
			out = append(out, entry)
		}
	}
	return out
}

func (a *API) trimAudit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Max int `json:"max"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Max <= 0 {
		body.Max = 1000
	}
	writeJSON(w, map[string]int{"removed": audit.Trim(a.state, body.Max)})
}

func (a *API) metrics(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"devices":        DeviceCount(a.state),
		"activeDevices":  ActiveDeviceCount(a.state),
		"suspended":      SuspendedDeviceCount(a.state),
		"versions":       VersionCount(a.state),
		"runningBatches": RunningBatchCount(a.state),
		"pendingTasks":   PendingTaskCount(a.state),
		"failedTasks":    FailedTaskCount(a.state),
		"receipts":       ReceiptCount(a.state),
		"audit":          AuditCount(a.state),
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	writeJSONStatus(w, http.StatusOK, value)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func parseInt(value string) int64 {
	var out int64
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			break
		}
		out = out*10 + int64(ch-'0')
	}
	return out
}
