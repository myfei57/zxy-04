package delivery

import "devicedeploy/internal/store"

// Stats summarizes delivery tasks.
func Stats(state *store.State) map[string]int {
	out := map[string]int{
		store.TaskPending:   0,
		store.TaskDelivered: 0,
		store.TaskAcked:     0,
		store.TaskFailed:    0,
	}
	for _, task := range state.Tasks() {
		out[task.Status]++
	}
	return out
}

// BatchProgress returns per-state counts for one batch.
func BatchProgress(state *store.State, batchID string) map[string]int {
	out := map[string]int{}
	for _, task := range state.TasksForBatch(batchID) {
		out[task.Status]++
	}
	return out
}

// AttemptTotal returns the sum of delivery attempts.
func AttemptTotal(state *store.State) int {
	total := 0
	for _, task := range state.Tasks() {
		total += task.Attempts
	}
	return total
}
