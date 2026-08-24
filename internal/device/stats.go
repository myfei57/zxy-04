package device

import "devicedeploy/internal/store"

// Stats counts devices per lifecycle state.
func Stats(state *store.State) map[string]int {
	out := map[string]int{
		store.DeviceProvisioned: 0,
		store.DeviceActive:      0,
		store.DeviceSuspended:   0,
		store.DeviceRetired:     0,
	}
	for _, device := range state.Devices() {
		out[device.Status]++
	}
	return out
}

// ConfirmedCount returns devices that confirmed at least one config.
func ConfirmedCount(state *store.State) int {
	return len(state.ConfirmedDevices())
}

// ConfirmedRatio returns the share of devices that confirmed the latest push.
func ConfirmedRatio(state *store.State) float64 {
	total := len(state.Devices())
	if total == 0 {
		return 0
	}
	return float64(ConfirmedCount(state)) / float64(total)
}
