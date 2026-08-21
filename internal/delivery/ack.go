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
	device, ok := state.Device(deviceID)
	if !ok {
		return errors.New("unknown device")
	}
	// Persist the receipt first: it is the durable proof of acknowledgement.
	// Only once it has landed does the device state advance to confirmed, so a
	// failed receipt write never leaves a confirmed device without a receipt —
	// the retry/sync path keys off ConfirmedVersion, so it re-enqueues instead
	// of skipping a device whose acknowledgement never became durable.
	receipt := &store.Receipt{
		DeviceID: deviceID,
		BatchID:  batchID,
		Version:  task.Version,
		AckedAt:  store.NowUTC(),
	}
	if err := state.PutReceipt(receipt); err != nil {
		return fmt.Errorf("persist receipt: %w", err)
	}
	device.ConfirmedVersion = task.Version
	if err := state.PutDevice(device); err != nil {
		return err
	}
	task.Status = store.TaskAcked
	task.AckedAt = receipt.AckedAt
	state.PutTask(task)
	return nil
}
