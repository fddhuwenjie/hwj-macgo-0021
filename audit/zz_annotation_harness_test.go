package audit_test

import (
    "testing"
    "time"
    "hwj-macgo-0021/audit"
    "hwj-macgo-0021/domain"
)

func TestAnnotationBug14(t *testing.T) {
    at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    first, _ := domain.NewEvidenceNode("e1", "proposal", "round-a", "note", "", 1, map[string]string{"v":"same"}, at)
    second, _ := domain.NewEvidenceNode("e1", "proposal", "round-b", "note", "", 1, map[string]string{"v":"same"}, at)
    if first.Hash == second.Hash { t.Fatalf("round identity omitted: %s", first.Hash) }
    base := audit.Event{Sequence:1, Timestamp:at, Actor:"reviewer", Action:"approve", EntityType:"proposal", EntityID:"a", Details:map[string]string{"v":"same"}}
    other := base; other.EntityID = "b"
    if base.ComputeHash() == other.ComputeHash() { t.Fatal("audit entity identity omitted") }
}

func TestAnnotationControlAnnotationBug14(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
