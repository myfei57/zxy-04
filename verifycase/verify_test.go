package verifycase

import (
	"testing"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestResumeNeverReschedulesAckedDevices(t *testing.T) {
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
	if err := delivery.Ack(state, d.ID, batch.ID); err != nil {
		t.Fatal(err)
	}
	if err := rollout.Pause(state, batch.ID); err != nil {
		t.Fatal(err)
	}
	if err := rollout.Resume(state, batch.ID); err != nil {
		t.Fatal(err)
	}
	task, _ := state.Task(d.ID)
	if task.Status == store.TaskPending {
		t.Fatal("resume rescheduled a device that already acked")
	}
	if task.Status != store.TaskAcked {
		t.Fatalf("acked task should stay acked, got %s", task.Status)
	}
}
