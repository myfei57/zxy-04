package verifycase

import (
	"testing"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestLateAckNeverOverridesSuspend(t *testing.T) {
	state := store.NewState(t.TempDir())
	group := fleet.CreateGroup(state, "gateway-group")
	region := fleet.CreateRegion(state, "cn-east", true)
	d, err := device.Register(state, "gw-1", group.ID, region.ID)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := rollout.Start(state, group.ID, "modem-config", "interval=60", region.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := delivery.Assign(state, batch.ID); !ok {
		t.Fatal("no task assigned")
	}
	if err := device.Suspend(state, d.ID); err != nil {
		t.Fatal(err)
	}
	if err := delivery.Ack(state, d.ID, batch.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := state.Device(d.ID)
	if after.Status != store.DeviceSuspended {
		t.Fatalf("late ack overwrote the suspended state, got %s", after.Status)
	}
}
