// Package health tracks device heartbeat and offline state.
package health

import (
	"errors"

	"devicedeploy/internal/store"
)

// ErrUnknownHealthDevice is returned when probing an unregistered device.
var ErrUnknownHealthDevice = errors.New("unknown health device")

// Probe records a heartbeat for a device.
func Probe(state *store.State, deviceID, status string) error {
	if _, ok := state.Device(deviceID); !ok {
		return ErrUnknownHealthDevice
	}
	return state.PutHealth(&store.HealthState{
		DeviceID: deviceID,
		Status:   status,
		LastSeen: store.NowUTC(),
	})
}

// Sweep marks devices as offline when their last heartbeat is older than the
// cutoff, without touching device lifecycle state.
func Sweep(state *store.State, cutoffSeconds int) int {
	return sweepByAge(state, cutoffSeconds)
}

func sweepByAge(state *store.State, cutoffSeconds int) int {
	count := 0
	for _, health := range state.HealthStates() {
		if health.Status == store.HealthOffline {
			continue
		}
		age := state.HealthAgeSeconds(health.DeviceID)
		if age >= cutoffSeconds {
			health.Status = store.HealthOffline
			_ = state.PutHealth(health)
			count++
		}
	}
	return count
}
