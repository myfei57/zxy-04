package device

import "devicedeploy/internal/store"

// IsActive reports whether a device can receive deliveries.
func IsActive(status string) bool {
	return status == store.DeviceActive
}

// IsSuspended reports whether a device is paused by an operator.
func IsSuspended(status string) bool {
	return status == store.DeviceSuspended
}

// IsRetired reports whether a device left the fleet.
func IsRetired(status string) bool {
	return status == store.DeviceRetired
}

// CanTransition is the device lifecycle state machine table.
func CanTransition(from, to string) bool {
	switch from {
	case store.DeviceProvisioned:
		return to == store.DeviceActive || to == store.DeviceRetired
	case store.DeviceActive:
		return to == store.DeviceSuspended || to == store.DeviceRetired
	case store.DeviceSuspended:
		return to == store.DeviceActive || to == store.DeviceRetired
	case store.DeviceRetired:
		return false
	}
	return false
}
