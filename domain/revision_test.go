package domain

import (
	"testing"
	"time"
)

// TestRevisionDeepCopyPreservesProposalAndChangesetAssociation is the
// regression test for the staged revision copy losing its proposal and
// changeset associations. DeepCopy must keep ProposalID and ChangeSetID so a
// staged/work copy of a revision remains linked to its proposal and changeset
// (the evidence chain depends on these links).
func TestRevisionDeepCopyPreservesProposalAndChangesetAssociation(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	original, err := NewRevision("rev-1", "proposal-1", "changeset-1", 1, Summary{Title: "t", Description: "d"}, now)
	if err != nil {
		t.Fatalf("new revision: %v", err)
	}

	cp := original.DeepCopy()
	if cp == nil {
		t.Fatal("DeepCopy returned nil")
	}
	if cp.ProposalID != original.ProposalID {
		t.Fatalf("ProposalID = %q, want %q (deep copy dropped proposal association)", cp.ProposalID, original.ProposalID)
	}
	if cp.ChangeSetID != original.ChangeSetID {
		t.Fatalf("ChangeSetID = %q, want %q (deep copy dropped changeset association)", cp.ChangeSetID, original.ChangeSetID)
	}
	if cp.Number != original.Number {
		t.Fatalf("Number = %d, want %d", cp.Number, original.Number)
	}
	if cp.Summary != original.Summary {
		t.Fatalf("Summary = %#v, want %#v", cp.Summary, original.Summary)
	}
	if cp.ID != original.ID || cp.Version != original.Version {
		t.Fatalf("identity fields not preserved: id=%q version=%d", cp.ID, cp.Version)
	}
}

// TestRevisionDeepCopyIsIndependent confirms the copy does not alias the
// original's mutable fields, so mutating either leaves the other intact.
func TestRevisionDeepCopyIsIndependent(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	original, err := NewRevision("rev-1", "proposal-1", "changeset-1", 1, Summary{Title: "original"}, now)
	if err != nil {
		t.Fatalf("new revision: %v", err)
	}

	cp := original.DeepCopy()
	cp.Summary.Title = "changed"
	if original.Summary.Title != "original" {
		t.Fatalf("DeepCopy aliases Summary: original now %q", original.Summary.Title)
	}
}

func TestRevisionDeepCopyNilIsSafe(t *testing.T) {
	var r *Revision
	if got := r.DeepCopy(); got != nil {
		t.Fatalf("nil DeepCopy = %v, want nil", got)
	}
}
