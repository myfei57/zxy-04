package fleet

import (
	"errors"

	"github.com/google/uuid"

	"devicedeploy/internal/store"
)

// ErrUnknownRegion is returned when a region is missing.
var ErrUnknownRegion = errors.New("unknown region")

// CreateRegion creates a rollout region.
func CreateRegion(state *store.State, name string, ready bool) *store.Region {
	region := &store.Region{
		ID:    uuid.NewString(),
		Name:  name,
		Ready: ready,
	}
	_ = state.PutRegion(region)
	return region
}

// SetRegionReady flips the ready flag of a region.
func SetRegionReady(state *store.State, regionID string, ready bool) error {
	region, ok := state.Region(regionID)
	if !ok {
		return ErrUnknownRegion
	}
	region.Ready = ready
	return state.PutRegion(region)
}

// ReadyRegions returns regions that acked their current state.
func ReadyRegions(state *store.State) []*store.Region {
	out := make([]*store.Region, 0)
	for _, region := range state.Regions() {
		if region.Ready {
			out = append(out, region)
		}
	}
	return out
}

// RegionStats summarizes region readiness.
func RegionStats(state *store.State) map[string]int {
	stats := map[string]int{"total": 0, "ready": 0}
	for _, region := range state.Regions() {
		stats["total"]++
		if region.Ready {
			stats["ready"]++
		}
	}
	return stats
}
