package device

import "devicedeploy/internal/store"

// FindByPrefix returns devices whose id starts with a prefix.
func FindByPrefix(state *store.State, prefix string) []*store.Device {
	return state.DevicesByPrefix(prefix)
}

// ByStatus returns devices in a lifecycle state.
func ByStatus(state *store.State, status string) []*store.Device {
	return state.DevicesByStatus(status)
}

// ReceivableDevices returns devices that can receive deliveries.
func ReceivableDevices(state *store.State) []*store.Device {
	out := make([]*store.Device, 0)
	for _, device := range state.Devices() {
		if IsActive(device.Status) {
			out = append(out, device)
		}
	}
	return out
}
