package verifycase

import (
	"testing"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestRetiredDeviceNeverRescheduled(t *testing.T) {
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
	task, ok := delivery.Assign(state, batch.ID)
	if !ok {
		t.Fatal("no task assigned")
	}
	task.Status = store.TaskFailed
	state.PutTask(task)
	if err := device.Retire(state, d.ID); err != nil {
		t.Fatal(err)
	}
	if got := delivery.RetrySweep(state); got != 0 {
		t.Fatalf("retired device was rescheduled: sweep touched %d tasks", got)
	}
	after, _ := state.Task(d.ID)
	if after.Status == store.TaskPending {
		t.Fatal("retired device re-entered the delivery queue")
	}
}
