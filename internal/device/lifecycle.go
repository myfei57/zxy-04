// Package device manages the device registry and lifecycle state machine.
package device

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

// ErrNotSuspended is returned when reactivating a device that is not paused.
var ErrNotSuspended = errors.New("device is not suspended")

// Register creates an active device in a group and region.
func Register(state *store.State, name, groupID, regionID string) (*store.Device, error) {
	if _, ok := state.Group(groupID); !ok {
		return nil, fleet.ErrUnknownGroup
	}
	if _, ok := state.Region(regionID); !ok {
		return nil, fleet.ErrUnknownRegion
	}
	device := &store.Device{
		ID:        uuid.NewString(),
		Name:      name,
		GroupID:   groupID,
		RegionID:  regionID,
		Status:    store.DeviceActive,
		CreatedAt: store.NowUTC(),
	}
	if err := state.PutDevice(device); err != nil {
		return nil, fmt.Errorf("register device: %w", err)
	}
	return device, nil
}

// Suspend pauses an active device because of an operator decision or risk.
func Suspend(state *store.State, deviceID string) error {
	device, ok := state.Device(deviceID)
	if !ok {
		return fleet.ErrUnknownDevice
	}
	if IsRetired(device.Status) {
		return fleet.ErrRetiredDevice
	}
	if !CanTransition(device.Status, store.DeviceSuspended) {
		return fmt.Errorf("cannot suspend device in state %s", device.Status)
	}
	device.Status = store.DeviceSuspended
	device.SuspendedAt = store.NowUTC()
	return state.PutDevice(device)
}

// Retire removes a device from the fleet.
func Retire(state *store.State, deviceID string) error {
	device, ok := state.Device(deviceID)
	if !ok {
		return fleet.ErrUnknownDevice
	}
	if IsRetired(device.Status) {
		return nil
	}
	device.Status = store.DeviceRetired
	device.RetiredAt = store.NowUTC()
	return state.PutDevice(device)
}

// Reactivate resumes a suspended device and re-evaluates unfinished rollouts
// so the device catches up on configurations it missed.
func Reactivate(state *store.State, deviceID string) error {
	device, ok := state.Device(deviceID)
	if !ok {
		return fleet.ErrUnknownDevice
	}
	if !IsSuspended(device.Status) {
		return ErrNotSuspended
	}
	device.Status = store.DeviceActive
	if err := state.PutDevice(device); err != nil {
		return fmt.Errorf("reactivate device: %w", err)
	}
	return rollout.Reevaluate(state, device)
}
