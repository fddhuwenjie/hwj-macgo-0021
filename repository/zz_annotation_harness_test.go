package repository_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug21(t *testing.T) {
    now := time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC)
    store := repository.NewMemoryStore()
    ent, err := repository.NewEntity("entity-copy", "snapshot", map[string]string{"value":"original"}, now)
    if err != nil { t.Fatal(err) }
    if err := store.Put(context.Background(), ent, 0); err != nil { t.Fatal(err) }
    first, err := store.Get(context.Background(), ent.ID); if err != nil { t.Fatal(err) }
    first.Data[0] ^= 0xff
    second, err := store.Get(context.Background(), ent.ID); if err != nil { t.Fatal(err) }
    var decoded map[string]string
    if err := second.Decode(&decoded); err != nil || decoded["value"] != "original" { t.Fatalf("stored=%q err=%v", second.Data, err) }

    snap, err := domain.NewApprovalSnapshot("snap1", "proposal1", "round1", "revision1", []string{"alice"}, []domain.Condition{domain.NewCondition("c1", "keep", true)}, now)
    if err != nil { t.Fatal(err) }
    copy := snap.DeepCopy()
    copy.ApprovedBy[0] = "mallory"
    copy.Conditions[0].Text = "changed"
    if snap.ApprovedBy[0] != "alice" || snap.Conditions[0].Text != "keep" { t.Fatalf("snapshot leaked=%+v", snap) }
}

func TestAnnotationControlAnnotationBug21(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
