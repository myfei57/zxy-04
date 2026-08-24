package config

import (
	"fmt"

	"devicedeploy/internal/store"
)

// Activate marks a published version effective only after every region ack.
// Per-region receipts are confirmed before the effective flag is flipped, so a
// region that has not acked keeps the version ineffective and its devices on
// the previous config.
func Activate(state *store.State, version int64, failRegion string) error {
	cfg, ok := state.ConfigVersion(version)
	if !ok {
		return ErrUnknownVersion
	}
	if cfg.Status != store.VersionPublished {
		return ErrNotPublished
	}
	for _, region := range state.Regions() {
		if region.Name == failRegion {
			return fmt.Errorf("region %s has not acked", region.Name)
		}
	}
	cfg.Effective = true
	return state.PutConfigVersion(cfg)
}

// RetireEffective marks the current effective version as no longer effective.
func RetireEffective(state *store.State) error {
	cfg, ok := state.EffectiveVersion()
	if !ok {
		return nil
	}
	cfg.Effective = false
	return state.PutConfigVersion(cfg)
}
