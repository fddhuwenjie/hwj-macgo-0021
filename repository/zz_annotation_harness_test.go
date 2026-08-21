package repository_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug09(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    store := repository.NewMemoryStore()
    original, _ := repository.NewEntity("item", "sample", map[string]string{"value":"v1"}, now)
    if err := store.Put(context.Background(), original, 0); err != nil { t.Fatal(err) }
    tx, _ := store.WithTransaction(context.Background())
    updated := original.Clone(); updated.Version = 2; updated.UpdatedAt = now.Add(time.Second); _ = updated.Encode(map[string]string{"value":"v2"})
    if err := tx.Put(context.Background(), updated, 1); err != nil { t.Fatal(err) }
    staged, err := tx.Get(context.Background(), "item")
    var decoded map[string]string
    if err == nil { err = staged.Decode(&decoded) }
    if err != nil || decoded["value"] != "v2" { t.Fatalf("staged=%v err=%v", decoded, err) }

    payload := map[string]string{"key":"original"}
    node, _ := domain.NewEvidenceNode("e1", "p1", "r1", "note", "", 1, payload, now)
    payload["key"] = "mutated"
    if node.Payload["key"] != "original" { t.Fatalf("payload alias=%v", node.Payload) }
}

func TestAnnotationControlAnnotationBug09(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
