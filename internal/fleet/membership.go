package fleet

import (
	"errors"

	"devicedeploy/internal/store"
)

// ErrUnknownGroup is returned when a group is missing.
var ErrUnknownGroup = errors.New("unknown group")

// AssignGroup moves a device into another fleet group.
func AssignGroup(state *store.State, deviceID, groupID string) error {
	if _, ok := state.Group(groupID); !ok {
		return ErrUnknownGroup
	}
	device, ok := state.Device(deviceID)
	if !ok {
		return ErrUnknownDevice
	}
	if device.Status == store.DeviceRetired {
		return ErrRetiredDevice
	}
	device.GroupID = groupID
	return state.PutDevice(device)
}

// Members returns device ids of a group.
func Members(state *store.State, groupID string) []string {
	out := make([]string, 0)
	for _, device := range state.DevicesInGroup(groupID) {
		out = append(out, device.ID)
	}
	return out
}

// MemberCount returns the number of devices in a group.
func MemberCount(state *store.State, groupID string) int {
	return len(state.DevicesInGroup(groupID))
}

// ErrUnknownDevice is shared with the device lifecycle helpers.
var ErrUnknownDevice = errors.New("unknown device")

// ErrRetiredDevice is returned when operating on a retired device.
var ErrRetiredDevice = errors.New("device retired")
