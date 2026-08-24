package delivery

import (
	"errors"
	"fmt"

	"devicedeploy/internal/store"
)

// ErrNoDeliveredTask is returned when a device has no delivered task to ack.
var ErrNoDeliveredTask = errors.New("no delivered task to ack")

// Ack records the device acknowledgement. The receipt is made durable before
// the device state advances, so a failed write never leaves a confirmed
// device without a receipt.
func Ack(state *store.State, deviceID, batchID string) error {
	task, ok := state.TaskForDeviceBatch(deviceID, batchID)
	if !ok || task.Status != store.TaskDelivered {
		return ErrNoDeliveredTask
	}
	receipt := &store.Receipt{
		DeviceID: deviceID,
		BatchID:  batchID,
		Version:  task.Version,
		AckedAt:  store.NowUTC(),
	}
	if err := state.PutReceipt(receipt); err != nil {
		return fmt.Errorf("persist receipt: %w", err)
	}
	task.Status = store.TaskAcked
	task.AckedAt = receipt.AckedAt
	state.PutTask(task)
	device, ok := state.Device(deviceID)
	if !ok {
		return errors.New("unknown device")
	}
	device.Status = store.DeviceActive
	device.ConfirmedVersion = task.Version
	return state.PutDevice(device)
}
