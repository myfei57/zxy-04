package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestRolloutStartWaitsForDurableVersion(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "versions"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	state := store.NewState(dir)
	group := fleet.CreateGroup(state, "gateway-group")
	region := fleet.CreateRegion(state, "cn-east", true)
	if _, err := device.Register(state, "gw-1", group.ID, region.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := rollout.Start(state, group.ID, "modem-config", "interval=60", region.ID); err == nil {
		t.Fatal("expected the config version write to fail")
	}
	for _, batch := range state.Batches() {
		if batch.Status == store.BatchRunning {
			t.Fatal("batch entered running although the config version was not durable")
		}
	}
}
