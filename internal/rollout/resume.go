package rollout

import (
	"errors"

	"devicedeploy/internal/store"
)

// Resume reopens a paused batch; devices that already acked are never
// rescheduled.
func Resume(state *store.State, batchID string) error {
	batch, ok := state.Batch(batchID)
	if !ok {
		return ErrUnknownBatch
	}
	if batch.Status != store.BatchPaused {
		return errors.New("batch is not paused")
	}
	batch.Status = store.BatchRunning
	if err := state.PutBatch(batch); err != nil {
		return err
	}
	for _, task := range state.TasksForBatch(batchID) {
		if task.Status == store.TaskAcked {
			continue
		}
		if task.Status != store.TaskPending {
			task.Status = store.TaskPending
			task.Attempts++
			task.LastAttemptAt = store.NowUTC()
			state.PutTask(task)
		}
	}
	return nil
}
