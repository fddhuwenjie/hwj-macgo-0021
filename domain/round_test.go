package domain

import (
	"testing"
	"time"
)

func TestRoundDeepCopyPreservesDecisionRoundID(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := NewRound(
		"round-1", "proposal-1", "revision-1", 1,
		Summary{Title: "summary"},
		[]ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	decision, err := NewDecision("d-1", "round-1", "p1", DecisionApprove, "idem-1", nil, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := round.AddDecision(*decision, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("AddDecision: %v", err)
	}

	cp := round.DeepCopy()
	if cp == nil {
		t.Fatal("DeepCopy returned nil")
	}
	if len(cp.Decisions) != 1 {
		t.Fatalf("copied decisions = %d, want 1", len(cp.Decisions))
	}
	got := cp.Decisions[0].RoundID
	if got != round.ID {
		t.Fatalf("decision RoundID after DeepCopy = %q, want %q (round id); "+
			"the defensive copy must preserve the round association and must not "+
			"substitute the proposal identifier", got, round.ID)
	}
	if got == round.ProposalID {
		t.Fatalf("decision RoundID after DeepCopy = proposal id %q; "+
			"copy re-attributed the decision to the proposal entity", got)
	}
	if err := ValidateRoundInvariants(cp); err != nil {
		t.Fatalf("copied round violates invariants: %v", err)
	}
	// Mutating the copy must not bleed back into the source.
	cp.Decisions[0].Verdict = DecisionReject
	if round.Decisions[0].Verdict != DecisionApprove {
		t.Fatalf("DeepCopy leaked decision mutation into source: %v", round.Decisions[0].Verdict)
	}
}

func TestRoundDeepCopyNilSafe(t *testing.T) {
	var r *Round
	if cp := r.DeepCopy(); cp != nil {
		t.Fatalf("DeepCopy(nil) = %v, want nil", cp)
	}
}
