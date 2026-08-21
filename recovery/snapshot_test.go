package recovery

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestSnapshotManagerPreservesSameVersionAtSameTime(t *testing.T) {
	dir := t.TempDir()
	manager := NewSnapshotManager(dir, 3)
	fixed := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	manager.SetClock(func() time.Time { return fixed })

	first, err := manager.TakeSnapshot(context.Background(), State{Version: 7, Data: map[string]string{"value": "first"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := manager.TakeSnapshot(context.Background(), State{Version: 7, Data: map[string]string{"value": "second"}})
	if err != nil {
		t.Fatal(err)
	}
	if first.File == second.File {
		t.Fatal("same-clock snapshots overwrote the same file")
	}
	snapshots, err := manager.ListSnapshots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 2 {
		t.Fatalf("snapshot count = %d, want 2", len(snapshots))
	}
	state, err := manager.ReadSnapshot(context.Background(), *second)
	if err != nil {
		t.Fatal(err)
	}
	if state.Version != 7 {
		t.Fatalf("version = %d, want 7", state.Version)
	}
}

func TestSnapshotManagerReadRejectsTampering(t *testing.T) {
	manager := NewSnapshotManager(t.TempDir(), 3)
	snapshot, err := manager.TakeSnapshot(context.Background(), State{Version: 2, Data: "original"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapshot.File, []byte(`{"version":2,"data":"changed"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.ReadSnapshot(context.Background(), *snapshot); err == nil {
		t.Fatal("tampered snapshot should fail checksum validation")
	}
}
