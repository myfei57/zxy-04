package health

import "devicedeploy/internal/store"

// Stats summarizes health tracking.
func Stats(state *store.State) map[string]int {
	out := map[string]int{"tracked": 0}
	for range state.HealthStates() {
		out["tracked"]++
	}
	return out
}

// OfflineCount returns the number of offline devices.
func OfflineCount(state *store.State) int {
	count := 0
	for _, health := range state.HealthStates() {
		if health.Status == store.HealthOffline {
			count++
		}
	}
	return count
}
