package rollout

import "devicedeploy/internal/store"

// Stats counts batches per state.
func Stats(state *store.State) map[string]int {
	out := map[string]int{
		store.BatchRunning:    0,
		store.BatchPaused:     0,
		store.BatchCompleted:  0,
		store.BatchRolledBack: 0,
	}
	for _, batch := range state.Batches() {
		out[batch.Status]++
	}
	return out
}

// RunningCount returns the number of running batches.
func RunningCount(state *store.State) int {
	return len(state.BatchesByStatus(store.BatchRunning))
}

// RolledBackCount returns the number of rolled back batches.
func RolledBackCount(state *store.State) int {
	return len(state.BatchesByStatus(store.BatchRolledBack))
}
