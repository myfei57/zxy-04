package verifycase

import (
	"testing"

	"devicedeploy/internal/config"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/store"
)

func TestActivationWaitsForRegionAcks(t *testing.T) {
	state := store.NewState(t.TempDir())
	fleet.CreateRegion(state, "cn-east", true)
	fleet.CreateRegion(state, "cn-south", true)
	version, err := config.PublishVersion(state, "modem-config", "interval=60")
	if err != nil {
		t.Fatal(err)
	}
	if err := config.Activate(state, version, "cn-south"); err == nil {
		t.Fatal("expected the region ack to fail")
	}
	cfg, _ := state.ConfigVersion(version)
	if cfg.Effective {
		t.Fatal("config version marked effective before all regions acked")
	}
}
