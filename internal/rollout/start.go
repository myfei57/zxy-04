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

// Start starts a rollout batch for a group and publishes its config version.
func Start(state *store.State, groupID, name, content, regionID string) (*store.RolloutBatch, error) {
	// Persist the config version before the batch becomes visible. Marking the
	// batch running first leaves operations staring at an idle rollout whose
	// devices have nothing to pull when the version fails to land on disk.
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
