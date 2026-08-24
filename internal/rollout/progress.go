package rollout

import (
	"devicedeploy/internal/delivery"
	"devicedeploy/internal/store"
)

// Progress returns the delivery progress of a batch.
func Progress(state *store.State, batchID string) map[string]int {
	return delivery.BatchProgress(state, batchID)
}

// CompletionRatio returns the share of the batch that acked.
func CompletionRatio(state *store.State, batchID string) float64 {
	progress := Progress(state, batchID)
	total := 0
	for _, count := range progress {
		total += count
	}
	if total == 0 {
		return 0
	}
	return float64(progress[store.TaskAcked]) / float64(total)
}
