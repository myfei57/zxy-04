package rollout

import (
	"fmt"

	"devicedeploy/internal/audit"
	"devicedeploy/internal/config"
	"devicedeploy/internal/delivery"
	"devicedeploy/internal/store"
)

// Rollback moves the batch to the previous published config and reschedules
// devices onto the target version.
func Rollback(state *store.State, batchID, reason string) (*store.ConfigVersion, error) {
	batch, ok := state.Batch(batchID)
	if !ok {
		return nil, ErrUnknownBatch
	}
	target, err := config.PreviousPublished(state, batch.Version)
	if err != nil {
		return nil, err
	}
	if err := config.RetireEffective(state); err != nil {
		return nil, err
	}
	target.Effective = true
	if err := state.PutConfigVersion(target); err != nil {
		return nil, err
	}
	batch.Status = store.BatchRolledBack
	batch.RollbackReason = reason
	batch.CompletedAt = store.NowUTC()
	if err := state.PutBatch(batch); err != nil {
		return nil, err
	}
	for _, device := range state.DevicesInGroupAndRegion(batch.GroupID, batch.RegionID) {
		if device.Status != store.DeviceActive {
			continue
		}
		delivery.ForceEnqueue(state, batch.ID, device.ID, target.Version)
	}
	if err := audit.Record(state, "rollout_rolled_back", batch.ID+" version="+fmt.Sprint(target.Version)+" reason="+reason); err != nil {
		return nil, err
	}
	return target, nil
}
