package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"devicedeploy/internal/delivery"
	"devicedeploy/internal/device"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/rollout"
	"devicedeploy/internal/store"
)

func TestAckReceiptDurableBeforeDeviceState(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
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
	if err := os.RemoveAll(filepath.Join(dir, "receipts")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "receipts"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := delivery.Ack(state, d.ID, batch.ID); err == nil {
		t.Fatal("expected the receipt write to fail")
	}
	after, _ := state.Device(d.ID)
	if after.ConfirmedVersion != 0 {
		t.Fatalf("device marked confirmed before the receipt was durable, version=%d", after.ConfirmedVersion)
	}
}
