// Package delivery manages config push tasks, acknowledgements and retries.
package delivery

import "devicedeploy/internal/store"

// LatestReceipt returns the most recent receipt of a device.
func LatestReceipt(state *store.State, deviceID string) (*store.Receipt, bool) {
	return state.Receipt(deviceID)
}

// AckedVersion returns the config version a device confirmed.
func AckedVersion(state *store.State, deviceID string) int64 {
	device, ok := state.Device(deviceID)
	if !ok {
		return 0
	}
	return device.ConfirmedVersion
}

// ReceiptCount returns the total number of receipts.
func ReceiptCount(state *store.State) int {
	return state.ReceiptCount()
}

// AckedTaskCount returns tasks confirmed by devices.
func AckedTaskCount(state *store.State) int {
	return len(state.TasksByStatus(store.TaskAcked))
}
