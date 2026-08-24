package rollout

import (
	"errors"

	"devicedeploy/internal/store"
)

// Pause suspends a running batch; no new tasks may be assigned while paused.
func Pause(state *store.State, batchID string) error {
	batch, ok := state.Batch(batchID)
	if !ok {
		return ErrUnknownBatch
	}
	if batch.Status != store.BatchRunning {
		return errors.New("batch is not running")
	}
	batch.Status = store.BatchPaused
	batch.PausedAt = store.NowUTC()
	return state.PutBatch(batch)
}

// PausedCount returns the number of paused batches.
func PausedCount(state *store.State) int {
	return len(state.BatchesByStatus(store.BatchPaused))
}
