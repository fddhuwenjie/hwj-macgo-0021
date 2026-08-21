package domain

import (
	"testing"
	"time"
)

func TestApprovalSnapshotDeepCopyIsolatesMutableFields(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	original, err := NewApprovalSnapshot(
		"snap-1", "prop-1", "round-1", "rev-1",
		[]string{"alice", "bob"},
		[]Condition{{ID: "c1", Text: "ship tests", Required: true}},
		now,
	)
	if err != nil {
		t.Fatalf("new snapshot: %v", err)
	}

	cp := original.DeepCopy()

	// Mutate the approvers and conditions returned by DeepCopy. The source
	// snapshot must be unaffected because the two are supposed to be
	// independent copies.
	cp.ApprovedBy[0] = "eve"
	cp.Conditions[0].Text = "no tests"

	if original.ApprovedBy[0] != "alice" {
		t.Fatalf("approver list shared between copies: original[0]=%q, want %q", original.ApprovedBy[0], "alice")
	}
	if original.Conditions[0].Text != "ship tests" {
		t.Fatalf("conditions shared between copies: original.Text=%q, want %q", original.Conditions[0].Text, "ship tests")
	}
	if original.Version != 1 || cp.Version != 1 {
		t.Fatalf("version moved without an explicit write: original=%d cp=%d", original.Version, cp.Version)
	}
}
