package recovery

import (
	"context"
	"testing"
	"time"
)

// takeAll writes three monotonically-newer snapshots at distinct wall-clock
// times so ListSnapshots has a deterministic old-to-new order.
func takeAll(t *testing.T, m *SnapshotManager) []Snapshot {
	t.Helper()
	base := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	data := []string{"oldest", "middle", "newest"}
	for i, d := range data {
		at := base.Add(time.Duration(i) * time.Second)
		m.SetClock(func() time.Time { return at })
		if _, err := m.TakeSnapshot(context.Background(), State{Version: 10 + i, Data: d}); err != nil {
			t.Fatalf("take snapshot %d: %v", i, err)
		}
	}
	return assertList(t, m)
}

func assertList(t *testing.T, m *SnapshotManager) []Snapshot {
	t.Helper()
	snaps, err := m.ListSnapshots(context.Background())
	if err != nil {
		t.Fatalf("list snapshots: %v", err)
	}
	return snaps
}

func readData(t *testing.T, m *SnapshotManager, s Snapshot) string {
	t.Helper()
	st, err := m.ReadSnapshot(context.Background(), s)
	if err != nil {
		t.Fatalf("read snapshot v%d: %v", s.Version, err)
	}
	switch v := st.Data.(type) {
	case string:
		return v
	default:
		t.Fatalf("unexpected snapshot data type %T", st.Data)
		return ""
	}
}

// TestSnapshotManagerKeepsNewestWhenRotationDropsOldest reproduces the original
// bug: with keep=2, taking a third snapshot deleted the newest one and left the
// oldest behind, because ListSnapshots sorted newest-first while rotateLocked
// evicted the slice head. Flipping the sort to oldest-first makes the head the
// oldest, so the most recent two survive.
func TestSnapshotManagerKeepsNewestWhenRotationDropsOldest(t *testing.T) {
	m := NewSnapshotManager(t.TempDir(), 2)

	// Three snapshots at increasing versions/times.
	base := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	for i, d := range []string{"oldest", "middle", "newest"} {
		at := base.Add(time.Duration(i) * time.Second)
		m.SetClock(func() time.Time { return at })
		if _, err := m.TakeSnapshot(context.Background(), State{Version: 10 + i, Data: d}); err != nil {
			t.Fatalf("take snapshot %d: %v", i, err)
		}
	}

	snaps, err := m.ListSnapshots(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(snaps) != 2 {
		t.Fatalf("snapshot count = %d, want 2", len(snaps))
	}

	// The recovery window must keep the latest two: middle (v11) and newest (v12).
	if snaps[0].Version != 11 || snaps[1].Version != 12 {
		t.Fatalf("surviving versions = [%d, %d], want [11, 12]", snaps[0].Version, snaps[1].Version)
	}

	// Query returns old-to-new order.
	if snaps[0].CreatedAt.After(snaps[1].CreatedAt) {
		t.Fatal("ListSnapshots must return oldest-to-newest")
	}

	// The newest payload survived; the oldest ("oldest", v10) was evicted.
	if got := readData(t, m, snaps[1]); got != "newest" {
		t.Fatalf("newest snapshot data = %q, want \"newest\"", got)
	}
	if got := readData(t, m, snaps[0]); got != "middle" {
		t.Fatalf("middle snapshot data = %q, want \"middle\"", got)
	}
}

// TestSnapshotManagerListOrderOldToNew asserts the query contract directly:
// independent of rotation, ListSnapshots orders snapshots oldest-first.
func TestSnapshotManagerListOrderOldToNew(t *testing.T) {
	m := NewSnapshotManager(t.TempDir(), 3) // generous keep so order is the focus
	snaps := takeAll(t, m)
	if len(snaps) != 3 {
		t.Fatalf("count = %d, want 3", len(snaps))
	}
	for i := 1; i < len(snaps); i++ {
		if !snaps[i-1].CreatedAt.Before(snaps[i].CreatedAt) {
			t.Fatalf("snapshots not old-to-new: index %d CreatedAt %v not before %v",
				i-1, snaps[i-1].CreatedAt, snaps[i].CreatedAt)
		}
		if snaps[i-1].Version >= snaps[i].Version {
			t.Fatalf("snapshots not old-to-new by version: %d before %d",
				snaps[i-1].Version, snaps[i].Version)
		}
	}
}

// TestSnapshotManagerRotateByTimeNotVersion guards the same-version tiebreak:
// two snapshots written for the same version at different times must keep the
// newer one and drop the older when rotating. This is the same bug surface with
// repeated versions (re-snapshotting unchanged state).
func TestSnapshotManagerRotateByTimeNotVersion(t *testing.T) {
	m := NewSnapshotManager(t.TempDir(), 2)
	base := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)

	for i, d := range []string{"v-a", "v-b", "v-c"} {
		at := base.Add(time.Duration(i) * time.Second)
		m.SetClock(func() time.Time { return at })
		if _, err := m.TakeSnapshot(context.Background(), State{Version: 5, Data: d}); err != nil {
			t.Fatalf("take snapshot %d: %v", i, err)
		}
	}

	snaps, err := m.ListSnapshots(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(snaps) != 2 {
		t.Fatalf("snapshot count = %d, want 2", len(snaps))
	}
	// Same version: keep the two newest by time.
	if got := readData(t, m, snaps[0]); got != "v-b" {
		t.Fatalf("older survivor = %q, want \"v-b\"", got)
	}
	if got := readData(t, m, snaps[1]); got != "v-c" {
		t.Fatalf("newer survivor = %q, want \"v-c\"", got)
	}
}
