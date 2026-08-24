package delivery

import "devicedeploy/internal/store"

// Enqueue adds a pending delivery task for a device unless one is already
// active for the batch.
func Enqueue(state *store.State, batchID, deviceID string, version int64) {
	if task, ok := state.TaskForDeviceBatch(deviceID, batchID); ok && task.Status != store.TaskFailed {
		return
	}
	task := &store.DeliveryTask{
		DeviceID: deviceID,
		BatchID:  batchID,
		Version:  version,
		Status:   store.TaskPending,
	}
	state.PutTask(task)
}

// ForceEnqueue replaces the delivery task of a device with a fresh pending
// task for the batch, used when a rollback must push a different version.
func ForceEnqueue(state *store.State, batchID, deviceID string, version int64) {
	task := &store.DeliveryTask{
		DeviceID: deviceID,
		BatchID:  batchID,
		Version:  version,
		Status:   store.TaskPending,
	}
	state.PutTask(task)
}

// Assign hands out the next pending task of a running batch to its device.
// The batch status is read fresh from the store on every call rather than
// assumed from when the batch started, so an operator pause takes effect
// immediately: a paused (or otherwise non-running) batch is never assigned new
// tasks.
func Assign(state *store.State, batchID string) (*store.DeliveryTask, bool) {
	batch, ok := state.Batch(batchID)
	if !ok || batch.Status != store.BatchRunning {
		return nil, false
	}
	for _, task := range state.TasksForBatch(batchID) {
		if task.Status != store.TaskPending {
			continue
		}
		device, ok := state.Device(task.DeviceID)
		if !ok || device.Status != store.DeviceActive {
			continue
		}
		task.Status = store.TaskDelivered
		task.Attempts++
		task.LastAttemptAt = store.NowUTC()
		state.PutTask(task)
		return task, true
	}
	return nil, false
}
