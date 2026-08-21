package rollout

import (
	"errors"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/store"
)

// ErrUnknownBatch is returned when a batch is missing.
var ErrUnknownBatch = errors.New("unknown rollout batch")

// Reevaluate makes sure a device is covered by every running rollout in its
// group and region that it has not confirmed yet.
func Reevaluate(state *store.State, device *store.Device) error {
	for _, batch := range state.Batches() {
		if batch.Status != store.BatchRunning {
			continue
		}
		if batch.GroupID != device.GroupID || batch.RegionID != device.RegionID {
			continue
		}
		if delivery.AckedVersion(state, device.ID) >= batch.Version {
			continue
		}
		delivery.Enqueue(state, batch.ID, device.ID, batch.Version)
	}
	return nil
}

// SyncTargets enqueues the batch for every active device of the group that is
// not yet covered, so devices added after the batch started are included.
func SyncTargets(state *store.State, batch *store.RolloutBatch) int {
	count := 0
	for _, device := range state.DevicesInGroupAndRegion(batch.GroupID, batch.RegionID) {
		if device.Status != store.DeviceActive {
			continue
		}
		if device.CreatedAt >= batch.StartedAt {
			continue
		}
		if delivery.AckedVersion(state, device.ID) >= batch.Version {
			continue
		}
		if _, ok := state.TaskForDeviceBatch(device.ID, batch.ID); ok {
			continue
		}
		delivery.Enqueue(state, batch.ID, device.ID, batch.Version)
		count++
	}
	return count
}

// Advance completes a running batch when every active device acked.
func Advance(state *store.State, batchID string) error {
	batch, ok := state.Batch(batchID)
	if !ok {
		return ErrUnknownBatch
	}
	if batch.Status != store.BatchRunning {
		return nil
	}
	if len(state.UnackedDevicesForBatch(batch)) != 0 {
		return nil
	}
	batch.Status = store.BatchCompleted
	batch.CompletedAt = store.NowUTC()
	return state.PutBatch(batch)
}

// UnackedCount returns active devices of the batch that have not acked.
func UnackedCount(state *store.State, batchID string) int {
	batch, ok := state.Batch(batchID)
	if !ok {
		return 0
	}
	return len(state.UnackedDevicesForBatch(batch))
}
