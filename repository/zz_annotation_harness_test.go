package repository_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug15(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    store := repository.NewMemoryStore()
    original, _ := repository.NewEntity("rev1", "revision", map[string]string{"value":"base"}, now)
    if err := store.Put(context.Background(), original, 0); err != nil { t.Fatal(err) }
    tx, _ := store.WithTransaction(context.Background())
    staged := original.Clone(); staged.Version = 2; staged.UpdatedAt = now.Add(time.Second); _ = staged.Encode(map[string]string{"value":"stale"})
    if err := tx.Put(context.Background(), staged, 1); err != nil { t.Fatal(err) }
    current := original.Clone(); current.Version = 2; current.UpdatedAt = now.Add(2*time.Second); _ = current.Encode(map[string]string{"value":"latest"})
    if err := store.Put(context.Background(), current, 1); err != nil { t.Fatal(err) }
    if err := tx.Commit(context.Background()); !errors.Is(err, repository.ErrConflict) { t.Fatalf("stale commit=%v", err) }
    got, _ := store.Get(context.Background(), "rev1"); var decoded map[string]string; _ = got.Decode(&decoded)
    if decoded["value"] != "latest" { t.Fatalf("value=%v", decoded) }
    domainRevision, _ := domain.NewRevision("r1", "p1", "change1", 1, domain.Summary{Title:"summary"}, now)
    copied := domainRevision.DeepCopy()
    if copied.ProposalID != "p1" || copied.ChangeSetID != "change1" { t.Fatalf("copy=%+v", copied) }
}

func TestAnnotationControlAnnotationBug15(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
