package delivery

import "devicedeploy/internal/store"

// RetrySweep re-enqueues failed tasks whose devices are still active.
func RetrySweep(state *store.State) int {
	count := 0
	for _, task := range state.FailedTasks() {
		device, ok := state.Device(task.DeviceID)
		if !ok || device.Status == store.DeviceRetired {
			continue
		}
		task.Status = store.TaskPending
		task.Attempts++
		task.LastAttemptAt = store.NowUTC()
		state.PutTask(task)
		count++
	}
	return count
}

// FailedCount returns the number of failed delivery tasks.
func FailedCount(state *store.State) int {
	return len(state.FailedTasks())
}
