package fleet

import "devicedeploy/internal/store"

// Stats summarizes groups and regions.
func Stats(state *store.State) map[string]int {
	return map[string]int{
		"groups":  state.GroupCount(),
		"regions": state.RegionCount(),
	}
}

// MembershipsByGroup returns member counts per group id.
func MembershipsByGroup(state *store.State) map[string]int {
	out := make(map[string]int)
	for _, group := range state.Groups() {
		out[group.ID] = MemberCount(state, group.ID)
	}
	return out
}
