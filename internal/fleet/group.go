// Package fleet manages device groups and rollout regions.
package fleet

import (
	"github.com/google/uuid"

	"devicedeploy/internal/store"
)

// CreateGroup creates a new fleet group.
func CreateGroup(state *store.State, name string) *store.FleetGroup {
	group := &store.FleetGroup{
		ID:   uuid.NewString(),
		Name: name,
	}
	_ = state.PutGroup(group)
	return group
}

// GroupNames returns the names of all groups.
func GroupNames(state *store.State) []string {
	out := make([]string, 0)
	for _, group := range state.Groups() {
		out = append(out, group.Name)
	}
	return out
}

// GroupCount returns the number of fleet groups.
func GroupCount(state *store.State) int {
	return state.GroupCount()
}
