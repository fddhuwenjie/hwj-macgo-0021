package recovery

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/journal"
)

func TestAnnotationBug11(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    manager := NewSnapshotManager(t.TempDir(), 2)
    manager.SetClock(func() time.Time { return now })
    for version := 1; version <= 3; version++ {
        if _, err := manager.TakeSnapshot(context.Background(), State{Version:version, Data:version}); err != nil { t.Fatal(err) }
    }
    snapshots, err := manager.ListSnapshots(context.Background())
    if err != nil || len(snapshots) != 2 || snapshots[0].Version != 2 || snapshots[1].Version != 3 {
        t.Fatalf("snapshots=%v err=%v", snapshots, err)
    }
    rotator := journal.NewRotator(journal.RotationPolicy{MaxEntries:2, MaxBytes:1024})
    if rotated, _ := rotator.Record(1); rotated { t.Fatal("rotated too early") }
    if rotated, segment := rotator.Record(1); !rotated || segment != "000001" { t.Fatalf("rotated=%v segment=%s", rotated, segment) }
}

func TestAnnotationControlAnnotationBug11(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
