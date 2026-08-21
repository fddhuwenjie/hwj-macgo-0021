package query

import "testing"

type blockerP struct{ ID string }
type blockerD struct{ P, R string }

func TestAnnotationBug02(t *testing.T) {
    participants := []blockerP{{ID: "p-a"}, {ID: "p-b"}}
    decisions := []blockerD{{P: "p-a", R: "round-a"}, {P: "p-b", R: "round-old"}}
    got := CurrentBlockers(participants, decisions, func(p blockerP) string { return p.ID }, func(d blockerD) string { return d.P }, func(d blockerD) string { return d.R }, "round-a")
    if len(got) != 1 || got[0].ID != "p-b" { t.Fatalf("blockers=%v", got) }
    unique := UniqueBy([]string{"a", "a", "b"}, func(s string) string { return s })
    if len(unique) != 2 { t.Fatalf("unique=%v", unique) }
}

func TestAnnotationControlAnnotationBug02(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
