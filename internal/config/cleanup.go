package config

import "devicedeploy/internal/store"

// Cleanup removes old draft versions beyond the newest keep drafts, leaving
// every published version intact.
func Cleanup(state *store.State, keep int) int {
	drafts := make([]*store.ConfigVersion, 0)
	for _, version := range state.ConfigVersions() {
		if version.Status == store.VersionDraft {
			drafts = append(drafts, version)
		}
	}
	removed := 0
	for len(drafts) > keep {
		oldest := drafts[0]
		drafts = drafts[1:]
		if err := state.RemoveConfigVersion(oldest.ID); err == nil {
			removed++
		}
	}
	return removed
}

// DraftCount returns the number of draft versions.
func DraftCount(state *store.State) int {
	count := 0
	for _, version := range state.ConfigVersions() {
		if version.Status == store.VersionDraft {
			count++
		}
	}
	return count
}
