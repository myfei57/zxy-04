package verifycase

import (
	"testing"

	"devicedeploy/internal/config"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestRollbackTargetIsPublishedOnly(t *testing.T) {
	state := store.NewState(t.TempDir())
	group := fleet.CreateGroup(state, "gateway-group")
	region := fleet.CreateRegion(state, "cn-east", true)
	if _, err := device.Register(state, "gw-1", group.ID, region.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := config.PublishVersion(state, "cfg-v1", "interval=60"); err != nil {
		t.Fatal(err)
	}
	batch, err := rollout.Start(state, group.ID, "cfg-batch", "interval=30", region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.CreateDraft(state, "cfg-draft", "interval=90"); err != nil {
		t.Fatal(err)
	}
	target, err := rollout.Rollback(state, batch.ID, "interval too low")
	if err != nil {
		t.Fatal(err)
	}
	if target.Version != 1 {
		t.Fatalf("rollback target must be the published version 1, got %d", target.Version)
	}
	if target.Status != store.VersionPublished {
		t.Fatalf("rollback target must be published, got %s", target.Status)
	}
}
