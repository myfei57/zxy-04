package audit

import "devicedeploy/internal/store"

// EventBreakdown returns the audit entries grouped by event with latest ids.
func EventBreakdown(state *store.State) map[string][]string {
	out := make(map[string][]string)
	for _, entry := range state.Audit() {
		out[entry.Event] = append(out[entry.Event], entry.ID)
	}
	return out
}

// DetailCount returns how many audit entries mention a keyword.
func DetailCount(state *store.State, keyword string) int {
	count := 0
	for _, entry := range state.Audit() {
		if len(entry.Detail) >= len(keyword) && entry.Detail[:len(keyword)] == keyword {
			count++
		}
	}
	return count
}
