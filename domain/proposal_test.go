package domain

import (
	"testing"
	"time"
)

func TestProposalRequestAdjustmentLandsOnPendingAndPreservesHistory(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	p, err := NewProposal("prop-1", created)
	if err != nil {
		t.Fatal(err)
	}
	p.AddRevisionID("rev-1", created.Add(time.Minute))
	p.AddRoundID("round-1", created.Add(2*time.Minute))
	if err := p.Submit(created.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	now := created.Add(4 * time.Minute)
	if err := p.RequestAdjustment(now); err != nil {
		t.Fatalf("RequestAdjustment: %v", err)
	}

	if p.State != ProposalPendingAdjustment {
		t.Fatalf("state = %q, want %q", p.State, ProposalPendingAdjustment)
	}
	if p.UpdatedAt != now {
		t.Fatalf("UpdatedAt = %v, want %v", p.UpdatedAt, now)
	}
	if p.CurrentRevisionID != "rev-1" || len(p.RevisionIDs) != 1 || len(p.RoundIDs) != 1 {
		t.Fatalf("revision/round links were lost: rev=%q revs=%v rounds=%v",
			p.CurrentRevisionID, p.RevisionIDs, p.RoundIDs)
	}
	if err := ValidateProposalInvariants(p); err != nil {
		t.Fatalf("invariants after request_adjustment: %v", err)
	}
}

func TestProposalWithdrawPreservesVersionAssociationsAndAdvancesTime(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	p, err := NewProposal("prop-2", created)
	if err != nil {
		t.Fatal(err)
	}
	p.AddRevisionID("rev-1", created.Add(time.Minute))
	p.AddRoundID("round-1", created.Add(2*time.Minute))
	if err := p.Submit(created.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	now := created.Add(5 * time.Minute)
	if err := p.Withdraw(now); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}

	if p.State != ProposalWithdrawn {
		t.Fatalf("state = %q, want %q", p.State, ProposalWithdrawn)
	}
	// The previously reported defect rewound UpdatedAt back to CreatedAt. A
	// terminal state change must move time forward.
	if !p.UpdatedAt.After(created) || p.UpdatedAt.Equal(created) {
		t.Fatalf("UpdatedAt = %v, want it to advance past CreatedAt %v", p.UpdatedAt, created)
	}
	if p.UpdatedAt != now {
		t.Fatalf("UpdatedAt = %v, want %v", p.UpdatedAt, now)
	}
	// Withdrawal is terminal, not an erasure: the evidence chain for prior
	// rounds and revisions must remain reachable.
	if p.CurrentRevisionID != "rev-1" {
		t.Fatalf("CurrentRevisionID = %q, want %q", p.CurrentRevisionID, "rev-1")
	}
	if len(p.RevisionIDs) != 1 || p.RevisionIDs[0] != "rev-1" {
		t.Fatalf("RevisionIDs = %v, want [rev-1]", p.RevisionIDs)
	}
	if len(p.RoundIDs) != 1 || p.RoundIDs[0] != "round-1" {
		t.Fatalf("RoundIDs = %v, want [round-1]", p.RoundIDs)
	}
}

func TestProposalWithdrawRejectsApprovedAndAlreadyWithdrawn(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	p, err := NewProposal("prop-3", created)
	if err != nil {
		t.Fatal(err)
	}
	p.AddRevisionID("rev-1", created.Add(time.Minute))
	if err := p.Submit(created.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := p.Approve(created.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := p.Withdraw(created.Add(3 * time.Minute)); err != ErrInvalidTransition {
		t.Fatalf("withdraw approved = %v, want ErrInvalidTransition", err)
	}

	w2, err := NewProposal("prop-4", created)
	if err != nil {
		t.Fatal(err)
	}
	w2.AddRevisionID("rev-2", created.Add(time.Minute))
	if err := w2.Submit(created.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := w2.Withdraw(created.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := w2.Withdraw(created.Add(3 * time.Minute)); err != ErrInvalidTransition {
		t.Fatalf("withdraw twice = %v, want ErrInvalidTransition", err)
	}
}

func TestProposalResubmitReturnsToSubmitted(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	p, err := NewProposal("prop-5", created)
	if err != nil {
		t.Fatal(err)
	}
	p.AddRevisionID("rev-1", created.Add(time.Minute))
	if err := p.Submit(created.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := p.RequestAdjustment(created.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	now := created.Add(3 * time.Minute)
	if err := p.Resubmit(now); err != nil {
		t.Fatalf("Resubmit: %v", err)
	}
	if p.State != ProposalSubmitted {
		t.Fatalf("state = %q, want %q", p.State, ProposalSubmitted)
	}
	if p.UpdatedAt != now {
		t.Fatalf("UpdatedAt = %v, want %v", p.UpdatedAt, now)
	}
}
