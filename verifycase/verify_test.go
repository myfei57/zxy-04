package verifycase

import (
	"testing"

	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestRolloutSnapshotIncludesNewDevices(t *testing.T) {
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
	second, err := device.Register(state, "gw-2", group.ID, region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := rollout.SyncTargets(state, batch); got == 0 {
		t.Fatal("rollout sync produced no new tasks for the newly registered device")
	}
	found := false
	for _, task := range state.Tasks() {
		if task.DeviceID == second.ID && task.BatchID == batch.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("newly registered device was not included by the rollout")
	}
}
