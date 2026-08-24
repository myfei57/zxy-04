// Package store owns the durable and in-memory state of the DeviceDeploy
// platform: devices, config versions, rollout batches, delivery tasks,
// receipts, fleet groups, regions, health states and audit entries.
package store

// Device lifecycle states.
const (
	DeviceProvisioned = "provisioned"
	DeviceActive      = "active"
	DeviceSuspended   = "suspended"
	DeviceRetired     = "retired"
)

// Delivery task states.
const (
	TaskPending   = "pending"
	TaskDelivered = "delivered"
	TaskAcked     = "acked"
	TaskFailed    = "failed"
)

// Rollout batch states.
const (
	BatchRunning    = "running"
	BatchPaused     = "paused"
	BatchCompleted  = "completed"
	BatchRolledBack = "rolled_back"
)

// Config version states.
const (
	VersionDraft     = "draft"
	VersionPublished = "published"
)

// Health states.
const (
	HealthHealthy  = "healthy"
	HealthDegraded = "degraded"
	HealthOffline  = "offline"
)

// Device is one managed endpoint under configuration rollout.
type Device struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	GroupID          string `json:"group_id"`
	RegionID         string `json:"region_id"`
	Status           string `json:"status"`
	ConfirmedVersion int64  `json:"confirmed_version"`
	CreatedAt        string `json:"created_at"`
	SuspendedAt      string `json:"suspended_at,omitempty"`
	RetiredAt        string `json:"retired_at,omitempty"`
}

// ConfigVersion is one published or draft configuration revision.
type ConfigVersion struct {
	ID          string `json:"id"`
	Version     int64  `json:"version"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Content     string `json:"content"`
	Effective   bool   `json:"effective"`
	CreatedAt   string `json:"created_at"`
	PublishedAt string `json:"published_at,omitempty"`
}

// RolloutBatch drives one configuration rollout for a fleet group.
type RolloutBatch struct {
	ID             string `json:"id"`
	GroupID        string `json:"group_id"`
	RegionID       string `json:"region_id"`
	Version        int64  `json:"version"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
	StartedAt      string `json:"started_at,omitempty"`
	PausedAt       string `json:"paused_at,omitempty"`
	CompletedAt    string `json:"completed_at,omitempty"`
	RollbackReason string `json:"rollback_reason,omitempty"`
}

// DeliveryTask tracks one device receiving one batch config.
type DeliveryTask struct {
	DeviceID      string `json:"device_id"`
	BatchID       string `json:"batch_id"`
	Version       int64  `json:"version"`
	Status        string `json:"status"`
	Attempts      int    `json:"attempts"`
	LastAttemptAt string `json:"last_attempt_at,omitempty"`
	AckedAt       string `json:"acked_at,omitempty"`
}

// Receipt is the durable acknowledgement of one delivered config.
type Receipt struct {
	DeviceID string `json:"device_id"`
	BatchID  string `json:"batch_id"`
	Version  int64  `json:"version"`
	AckedAt  string `json:"acked_at"`
}

// FleetGroup is one device grouping used by rollouts.
type FleetGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Region is one rollout distribution region.
type Region struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Ready bool   `json:"ready"`
}

// HealthState is the last known device health.
type HealthState struct {
	DeviceID string `json:"device_id"`
	Status   string `json:"status"`
	LastSeen string `json:"last_seen"`
}

// AuditEntry is one sanitized platform operation record.
type AuditEntry struct {
	ID     string `json:"id"`
	Event  string `json:"event"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}

// RolloutMetrics counts batch outcomes.
type RolloutMetrics struct {
	Running    int `json:"running"`
	Paused     int `json:"paused"`
	Completed  int `json:"completed"`
	RolledBack int `json:"rolled_back"`
}
