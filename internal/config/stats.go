package config

import "devicedeploy/internal/store"

// Stats summarizes config versions.
func Stats(state *store.State) map[string]int {
	out := map[string]int{
		"total":     state.VersionCount(),
		"published": 0,
		"draft":     0,
		"effective": 0,
	}
	for _, version := range state.ConfigVersions() {
		out[version.Status]++
		if version.Effective {
			out["effective"]++
		}
	}
	return out
}

// EffectiveVersion returns the currently effective version number.
func EffectiveVersion(state *store.State) int64 {
	cfg, ok := state.EffectiveVersion()
	if !ok {
		return 0
	}
	return cfg.Version
}

// PublishedNames returns names of published versions.
func PublishedNames(state *store.State) []string {
	out := make([]string, 0)
	for _, version := range state.PublishedVersions() {
		out = append(out, version.Name)
	}
	return out
}
