package verifycase

import (
	"testing"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestPausedRolloutStopsAssigning(t *testing.T) {
	state := store.NewState(t.TempDir())
	group := fleet.CreateGroup(state, "gateway-group")
	region := fleet.CreateRegion(state, "cn-east", true)
	if _, err := device.Register(state, "gw-1", group.ID, region.ID); err != nil {
		t.Fatal(err)
	}
	batch, err := rollout.Start(state, group.ID, "modem-config", "interval=60", region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := rollout.Pause(state, batch.ID); err != nil {
		t.Fatal(err)
	}
	if task, ok := delivery.Assign(state, batch.ID); ok {
		t.Fatalf("paused rollout assigned task for device %s", task.DeviceID)
	}
}
