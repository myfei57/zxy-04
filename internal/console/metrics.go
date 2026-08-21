// Package console exposes the DeviceDeploy dashboard: JSON APIs, embedded
// pages and status metrics.
package console

import "devicedeploy/internal/store"

// DeviceCount returns the total number of devices.
func DeviceCount(state *store.State) int {
	return state.DeviceCount()
}

// ActiveDeviceCount returns active devices.
func ActiveDeviceCount(state *store.State) int {
	return len(state.ActiveDevices())
}

// SuspendedDeviceCount returns suspended devices.
func SuspendedDeviceCount(state *store.State) int {
	return len(state.DevicesByStatus(store.DeviceSuspended))
}

// RunningBatchCount returns running rollout batches.
func RunningBatchCount(state *store.State) int {
	return len(state.BatchesByStatus(store.BatchRunning))
}

// PendingTaskCount returns pending delivery tasks.
func PendingTaskCount(state *store.State) int {
	return len(state.PendingTasks())
}

// FailedTaskCount returns failed delivery tasks.
func FailedTaskCount(state *store.State) int {
	return len(state.FailedTasks())
}

// VersionCount returns the total number of config versions.
func VersionCount(state *store.State) int {
	return state.VersionCount()
}

// AuditCount returns the total number of audit entries.
func AuditCount(state *store.State) int {
	return state.AuditCount()
}

// ReceiptCount returns the total number of receipts.
func ReceiptCount(state *store.State) int {
	return state.ReceiptCount()
}
