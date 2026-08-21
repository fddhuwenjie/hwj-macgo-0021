package query

import (
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// decisionTaggedTo returns a decision whose RoundID is explicitly set, so a
// test can simulate the corruption where a defensive copy re-attributes a
// decision to the proposal identifier instead of the round identifier.
func decisionTaggedTo(t *testing.T, id, roundID, participant string, verdict domain.DecisionVerdict, at time.Time) domain.Decision {
	t.Helper()
	value, err := domain.NewDecision(id, roundID, participant, verdict, id, nil, at)
	if err != nil {
		t.Fatal(err)
	}
	return *value
}

// TestBuildRoundHealthRejectsProposalTaggedDecision guards the cross-entity
// ownership contract: a decision whose RoundID was corrupted to the proposal
// identifier must NOT count as a current-round decision. Before the fix,
// BuildRoundHealth accepted decision.RoundID == round.ProposalID and could
// therefore report "approval complete" on a defensive copy whose decisions had
// been re-attributed to the proposal entity.
func TestBuildRoundHealthRejectsProposalTaggedDecision(t *testing.T) {
	round := testRound(t)
	base := round.CreatedAt.Add(time.Minute)
	// d-proposal is a real approval but its RoundID points at the proposal,
	// simulating the pollution produced by the old Round.DeepCopy().
	round.Decisions = []domain.Decision{
		decisionTaggedTo(t, "d-proposal", round.ProposalID, "p1", domain.DecisionApprove, base),
		decisionTaggedTo(t, "d-good", round.ID, "p2", domain.DecisionApprove, base),
	}

	report := BuildRoundHealth(round, base.Add(time.Minute))
	if !report.Validate() {
		t.Fatalf("report should still validate: %#v", report)
	}
	if len(report.InvalidDecisionIDs) != 1 || report.InvalidDecisionIDs[0] != "d-proposal" {
		t.Fatalf("expected only d-proposal in invalid list, got %#v", report.InvalidDecisionIDs)
	}
	if report.DecidedCount != 1 {
		t.Fatalf("decided count = %d, want 1 (only the round-owned decision counts)", report.DecidedCount)
	}
	// With p1 (weight 3) excluded as invalid, only p2 (weight 1) approves, so
	// the round cannot be quorum-met and must not look complete.
	if report.AllParticipantsDone {
		t.Fatalf("report claims all participants done despite the proposal-tagged decision being invalid: %#v", report)
	}
	if report.ApprovedWeight != 1 || report.QuorumMet {
		t.Fatalf("approval = %d quorum=%v, want 1/false", report.ApprovedWeight, report.QuorumMet)
	}
}

// TestBuildRoundTimelineRejectsProposalTaggedDecision keeps health and timeline
// in lock step: a decision tagged to the proposal identifier is dropped from
// the timeline exactly as it is excluded from the health summary.
func TestBuildRoundTimelineRejectsProposalTaggedDecision(t *testing.T) {
	round := testRound(t)
	base := round.CreatedAt.Add(time.Minute)
	round.Decisions = []domain.Decision{
		decisionTaggedTo(t, "d-proposal", round.ProposalID, "p1", domain.DecisionApprove, base),
		decisionTaggedTo(t, "d-good", round.ID, "p2", domain.DecisionApprove, base),
	}

	events := BuildRoundTimeline(round, nil, DefaultTimelineOptions())
	seen := map[string]bool{}
	for _, e := range events {
		if e.Kind == TimelineDecision {
			seen[e.ID] = true
		}
	}
	if seen["d-proposal"] {
		t.Fatalf("timeline must not include the proposal-tagged decision; events = %#v", events)
	}
	if !seen["d-good"] {
		t.Fatalf("timeline must include the round-owned decision; events = %#v", events)
	}
	if !ValidateTimeline(round, events) {
		t.Fatalf("timeline should validate: %#v", events)
	}
}
