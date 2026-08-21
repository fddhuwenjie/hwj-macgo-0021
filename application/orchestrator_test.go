package application

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestRunStepsCompensatesInReverseOrder guards the saga invariant that
// compensations run in reverse order. Later steps build on state produced by
// earlier steps, so an earlier step's Undo cannot restore a consistent state
// until the steps that depend on it have been reverted.
func TestRunStepsCompensatesInReverseOrder(t *testing.T) {
	var order []string
	track := func(name string) func(context.Context) error {
		return func(context.Context) error { order = append(order, name); return nil }
	}
	steps := []Step{
		{Name: "a", Run: track("run-a"), Undo: track("undo-a")},
		{Name: "b", Run: track("run-b"), Undo: track("undo-b")},
		{Name: "c", Run: track("run-c"), Undo: track("undo-c")},
		{Name: "d", Run: func(context.Context) error { return errors.New("d failed") }},
	}
	err := RunSteps(context.Background(), steps)
	if err == nil {
		t.Fatal("expected error from failing step")
	}
	want := []string{"run-a", "run-b", "run-c", "undo-c", "undo-b", "undo-a"}
	if len(order) != len(want) {
		t.Fatalf("order len = %d, want %d (%v)", len(order), len(want), order)
	}
	for i, got := range order {
		if got != want[i] {
			t.Fatalf("order[%d] = %q, want %q (full: %v)", i, got, want[i], order)
		}
	}
}

// TestRunStepsCompensationErrorIsReported ensures a failing Undo surfaces
// both the original failure and the compensation error, and that the
// compensation which errored ran before the earlier step's (reverse order).
func TestRunStepsCompensationErrorIsReported(t *testing.T) {
	var order []string
	steps := []Step{
		{Name: "a", Run: func(context.Context) error { order = append(order, "run-a"); return nil },
			Undo: func(context.Context) error { order = append(order, "undo-a"); return nil }},
		{Name: "b", Run: func(context.Context) error { order = append(order, "run-b"); return nil },
			Undo: func(context.Context) error { order = append(order, "undo-b"); return errors.New("undo-b boom") }},
		{Name: "c", Run: func(context.Context) error { return errors.New("c failed") }},
	}
	err := RunSteps(context.Background(), steps)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "c failed") {
		t.Fatalf("err = %q, want it to reference the original failure c failed", err)
	}
	if !strings.Contains(err.Error(), "undo-b") {
		t.Fatalf("err = %q, want it to reference the compensation failure undo-b", err)
	}
	// The first compensation attempted must be the most recent successful
	// step (b), proving reverse order — forward order would have tried a first.
	if len(order) < 3 || order[2] != "undo-b" {
		t.Fatalf("first compensation = %v, want undo-b (reverse order); order=%v", orderAt(order, 2), order)
	}
}

func orderAt(order []string, i int) string {
	if i < len(order) {
		return order[i]
	}
	return ""
}
