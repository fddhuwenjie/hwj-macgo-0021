package domain

import (
	"testing"
	"time"
)

func newTestRound(t *testing.T, now time.Time) *Round {
	t.Helper()
	round, err := NewRound("round-1", "proposal-1", "revision-1", 1, Summary{Title: "summary"}, []ParticipantSnapshot{
		{ID: "p1", Weight: 1, JoinedAt: now},
		{ID: "p2", Weight: 1, JoinedAt: now},
	}, now)
	if err != nil {
		t.Fatalf("NewRound: %v", err)
	}
	return round
}

// TestHasDecisionMatchesSameParticipantSameKey is the root-cause regression for
// the duplicate-retry bug. A retry carries the same (participant, idempotency key)
// pair and must be recognized as a duplicate so the round state stays unchanged.
// Previously HasDecision matched on ParticipantID inequality, so the same-participant
// retry never registered as a duplicate and AddDecision appended a second decision
// while bumping the round version.
func TestHasDecisionMatchesSameParticipantSameKey(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round := newTestRound(t, now)

	decision, err := NewDecision("d-1", "round-1", "p1", DecisionApprove, "idem-1", nil, now)
	if err != nil {
		t.Fatalf("NewDecision: %v", err)
	}
	if err := round.AddDecision(*decision, now); err != nil {
		t.Fatalf("AddDecision first: %v", err)
	}

	if !round.HasDecision("p1", "idem-1") {
		t.Fatalf("HasDecision(p1, idem-1) = false, want true (same-participant retry must be a duplicate)")
	}
	// A different participant reusing the same key is its own decision, not a
	// duplicate of p1's decision.
	if round.HasDecision("p2", "idem-1") {
		t.Fatalf("HasDecision(p2, idem-1) = true, want false (different participant is not a duplicate of p1)")
	}
}

func TestAddDecisionRejectsDuplicateRetryKeepingStateUnchanged(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round := newTestRound(t, now)

	first, err := NewDecision("d-1", "round-1", "p1", DecisionApprove, "idem-1", nil, now)
	if err != nil {
		t.Fatalf("NewDecision first: %v", err)
	}
	if err := round.AddDecision(*first, now); err != nil {
		t.Fatalf("AddDecision first: %v", err)
	}
	versionBefore := round.Version
	decisionsBefore := len(round.Decisions)
	updatedBefore := round.UpdatedAt

	// Retry: same participant, same idempotency key. This must be rejected as a
	// duplicate and must not mutate round state.
	retry, err := NewDecision("d-2", "round-1", "p1", DecisionApprove, "idem-1", nil, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("NewDecision retry: %v", err)
	}
	err = round.AddDecision(*retry, now.Add(time.Minute))
	if err != ErrDecisionDuplicate {
		t.Fatalf("AddDecision retry err = %v, want %v", err, ErrDecisionDuplicate)
	}
	if round.Version != versionBefore {
		t.Fatalf("round version mutated on duplicate retry: got %d want %d", round.Version, versionBefore)
	}
	if len(round.Decisions) != decisionsBefore {
		t.Fatalf("round decisions grew on duplicate retry: got %d want %d", len(round.Decisions), decisionsBefore)
	}
	if !round.UpdatedAt.Equal(updatedBefore) {
		t.Fatalf("round updated_at mutated on duplicate retry: got %v want %v", round.UpdatedAt, updatedBefore)
	}
	if round.Decisions[0].ID != "d-1" {
		t.Fatalf("first decision replaced on retry: got %q want d-1", round.Decisions[0].ID)
	}
}

func TestValidateDecisionAgainstRoundFlagsDuplicateRetry(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round := newTestRound(t, now)

	first, err := NewDecision("d-1", "round-1", "p1", DecisionApprove, "idem-1", nil, now)
	if err != nil {
		t.Fatalf("NewDecision first: %v", err)
	}
	if err := round.AddDecision(*first, now); err != nil {
		t.Fatalf("AddDecision first: %v", err)
	}

	retry, err := NewDecision("d-2", "round-1", "p1", DecisionApprove, "idem-1", nil, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("NewDecision retry: %v", err)
	}
	if err := ValidateDecisionAgainstRound(*retry, round); err != ErrDecisionDuplicate {
		t.Fatalf("ValidateDecisionAgainstRound retry err = %v, want %v", err, ErrDecisionDuplicate)
	}
}
