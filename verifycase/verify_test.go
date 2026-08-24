package verifycase

import (
	"testing"

	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestReactivatedDeviceGetsRollout(t *testing.T) {
	state := store.NewState(t.TempDir())
	group := fleet.CreateGroup(state, "gateway-group")
	region := fleet.CreateRegion(state, "cn-east", true)
	d, err := device.Register(state, "gw-1", group.ID, region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := device.Suspend(state, d.ID); err != nil {
		t.Fatal(err)
	}
	batch, err := rollout.Start(state, group.ID, "modem-config", "interval=60", region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := device.Reactivate(state, d.ID); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, task := range state.Tasks() {
		if task.DeviceID == d.ID && task.BatchID == batch.ID && task.Status == store.TaskPending {
			found = true
		}
	}
	if !found {
		t.Fatal("reactivated device did not get a delivery task for the running rollout")
	}
}
