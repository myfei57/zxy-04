// Package audit records sanitized DeviceDeploy operations.
package audit

import (
	"github.com/google/uuid"

	"devicedeploy/internal/store"
)

// Record appends one audit entry.
func Record(state *store.State, event, detail string) error {
	state.AppendAudit(store.AuditEntry{
		ID:     uuid.NewString(),
		Event:  event,
		Detail: detail,
		At:     store.NowUTC(),
	})
	return nil
}

// Summary returns per-event counts.
func Summary(state *store.State) map[string]int {
	counts := make(map[string]int)
	for _, entry := range state.Audit() {
		counts[entry.Event]++
	}
	return counts
}

// LastN returns the newest n audit entries.
func LastN(state *store.State, n int) []store.AuditEntry {
	all := state.Audit()
	if n <= 0 || len(all) <= n {
		return all
	}
	return all[len(all)-n:]
}

// Trim keeps only the newest max entries in the audit trail.
func Trim(state *store.State, max int) int {
	all := state.Audit()
	if len(all) <= max {
		return 0
	}
	removed := len(all) - max
	state.ReplaceAudit(all[len(all)-max:])
	return removed
}
