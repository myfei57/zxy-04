// Package rollout orchestrates config gray releases over fleet groups.
package rollout

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"devicedeploy/internal/config"
	"devicedeploy/internal/delivery"
	"devicedeploy/internal/store"
)

// ErrVersionNotPublished is returned when the batch version is not durable.
var ErrVersionNotPublished = errors.New("config version is not published")

// Start publishes a new config version and starts a rollout batch for a
// group; the version must be durable before the batch enters running.
func Start(state *store.State, groupID, name, content, regionID string) (*store.RolloutBatch, error) {
	version, err := config.PublishVersion(state, name, content)
	if err != nil {
		return nil, fmt.Errorf("publish config version: %w", err)
	}
	batch := &store.RolloutBatch{
		ID:        uuid.NewString(),
		GroupID:   groupID,
		RegionID:  regionID,
		Version:   version,
		Status:    store.BatchRunning,
		CreatedAt: store.NowUTC(),
		StartedAt: store.NowUTC(),
	}
	if err := state.PutBatch(batch); err != nil {
		return nil, fmt.Errorf("persist rollout batch: %w", err)
	}
	for _, device := range state.DevicesInGroupAndRegion(groupID, regionID) {
		if device.Status != store.DeviceActive {
			continue
		}
		delivery.Enqueue(state, batch.ID, device.ID, version)
	}
	return batch, nil
}
