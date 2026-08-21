package config

import (
	"fmt"

	"devicedeploy/internal/store"
)

// Activate marks a published version effective only after every region ack.
func Activate(state *store.State, version int64, failRegion string) error {
	for _, region := range state.Regions() {
		if region.ID == failRegion {
			return fmt.Errorf("region %s has not acked", region.ID)
		}
	}
	cfg, ok := state.ConfigVersion(version)
	if !ok {
		return ErrUnknownVersion
	}
	if cfg.Status != store.VersionPublished {
		return ErrNotPublished
	}
	if err := RetireEffective(state); err != nil {
		return err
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
