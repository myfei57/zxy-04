package health

import "devicedeploy/internal/store"

// Status returns the current health of a device.
func Status(state *store.State, deviceID string) (string, bool) {
	health, ok := state.Health(deviceID)
	if !ok {
		return "", false
	}
	return health.Status, true
}

// Overall returns health counts.
func Overall(state *store.State) map[string]int {
	out := map[string]int{
		store.HealthHealthy:  0,
		store.HealthDegraded: 0,
		store.HealthOffline:  0,
	}
	for _, health := range state.HealthStates() {
		out[health.Status]++
	}
	return out
}

// HealthyRatio returns the share of devices seen healthy.
func HealthyRatio(state *store.State) float64 {
	total := len(state.HealthStates())
	if total == 0 {
		return 0
	}
	healthy := 0
	for _, health := range state.HealthStates() {
		if health.Status == store.HealthHealthy {
			healthy++
		}
	}
	return float64(healthy) / float64(total)
}
