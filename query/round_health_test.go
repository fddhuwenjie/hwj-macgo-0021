package query

import (
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

func testRound(t *testing.T) *domain.Round {
	t.Helper()
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound(
		"round-1", "proposal-1", "revision-1", 1,
		domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{
			{ID: "p1", Name: "Alice", Role: "owner", Weight: 3, JoinedAt: now},
			{ID: "p2", Name: "Bob", Role: "risk", Weight: 1, JoinedAt: now},
			{ID: "p3", Name: "Carol", Role: "legal", Weight: 1, JoinedAt: now},
		}, now,
	)
	if err != nil {
		t.Fatal(err)
	}
	return round
}

func decision(t *testing.T, id, participant string, verdict domain.DecisionVerdict, at time.Time) domain.Decision {
	t.Helper()
	value, err := domain.NewDecision(id, "round-1", participant, verdict, id, nil, at)
	if err != nil {
		t.Fatal(err)
	}
	return *value
}

func TestBuildRoundHealthUsesFrozenWeightsAndLatestDecision(t *testing.T) {
	round := testRound(t)
	base := round.CreatedAt.Add(time.Minute)
	round.Decisions = []domain.Decision{
		decision(t, "d-1", "p1", domain.DecisionApprove, base),
		decision(t, "d-2", "p1", domain.DecisionRequestChanges, base.Add(time.Minute)),
		decision(t, "d-3", "p2", domain.DecisionApprove, base),
		decision(t, "d-4", "unknown", domain.DecisionApprove, base),
	}
	report := BuildRoundHealth(round, base.Add(2*time.Minute))
	if !report.Validate() {
		t.Fatalf("report should validate: %#v", report)
	}
	if report.TotalWeight != 5 || report.RequiredWeight != 3 {
		t.Fatalf("weights = %d/%d", report.TotalWeight, report.RequiredWeight)
	}
	if report.DecidedCount != 2 || report.PendingCount != 1 {
		t.Fatalf("decision counts = %d/%d", report.DecidedCount, report.PendingCount)
	}
	if report.ApprovedWeight != 1 || report.QuorumMet {
		t.Fatalf("approval = %d quorum=%v", report.ApprovedWeight, report.QuorumMet)
	}
	if len(report.DuplicateDecisionIDs) != 1 || report.DuplicateDecisionIDs[0] != "d-2" {
		t.Fatalf("duplicates = %#v", report.DuplicateDecisionIDs)
	}
	if len(report.InvalidDecisionIDs) != 1 || report.InvalidDecisionIDs[0] != "d-4" {
		t.Fatalf("invalid = %#v", report.InvalidDecisionIDs)
	}
	if _, ok := report.Participant("p1"); !ok {
		t.Fatal("p1 should be present")
	}
}

func TestRoundHealthFiltersAndPagesDefensively(t *testing.T) {
	round := testRound(t)
	base := round.CreatedAt.Add(time.Minute)
	round.Decisions = []domain.Decision{
		decision(t, "d-1", "p1", domain.DecisionApprove, base),
		decision(t, "d-2", "p2", domain.DecisionReject, base),
	}
	report := BuildRoundHealth(round, base)
	pending := report.FilterParticipants("", true)
	if pending.PendingCount != 1 || pending.ParticipantCount != 1 || pending.BlockingParticipant[0] != "p3" {
		t.Fatalf("pending view = %#v", pending)
	}
	page, err := report.PageParticipants(1, 2)
	if err != nil || page.Page.Total != 3 || len(page.Items) != 2 {
		t.Fatalf("page = %#v err=%v", page, err)
	}
	if report.DecisionRatio() != 2.0/3.0 || report.ApprovalWeightRatio() != 3.0/5.0 || !report.IsBlocked() {
		t.Fatalf("ratios/blocker incorrect: %#v", report)
	}
}

func TestBuildRoundTimelineOrdersEqualTimestamps(t *testing.T) {
	round := testRound(t)
	at := round.CreatedAt.Add(time.Minute)
	round.Decisions = []domain.Decision{decision(t, "d-1", "p1", domain.DecisionApprove, at)}
	evidence, err := domain.NewEvidenceNode("e-1", "proposal-1", "round-1", "snapshot", "", 1, map[string]string{"ok": "true"}, at)
	if err != nil {
		t.Fatal(err)
	}
	events := BuildRoundTimeline(round, []domain.EvidenceNode{*evidence}, DefaultTimelineOptions())
	if len(events) != 3 || events[0].Kind != TimelineRound || events[1].Kind != TimelineEvidence || events[2].Kind != TimelineDecision {
		t.Fatalf("events = %#v", events)
	}
	if !ValidateTimeline(round, events) {
		t.Fatal("timeline should validate")
	}
	digest := SummarizeTimeline(events)
	if digest.Total != 3 || !digest.HasEvidence || !digest.HasDecision {
		t.Fatalf("digest = %#v", digest)
	}
	filtered := FilterTimeline(events, TimelineDecision, "p1")
	if len(filtered) != 1 || filtered[0].ID != "d-1" {
		t.Fatalf("filtered = %#v", filtered)
	}
}

// TestBuildRoundTimelineIsolatesEvidenceAcrossRounds guards the cross-round
// evidence leak: a node bound to round-1 must never surface in round-2's
// timeline just because both rounds share proposal-1. Round-bound evidence is
// scoped to its own round; only proposal-level evidence (empty RoundID) is
// shared across rounds of the same proposal.
func TestBuildRoundTimelineIsolatesEvidenceAcrossRounds(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round1, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	round2, err := domain.NewRound("round-2", "proposal-1", "revision-2", 2, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	round1Evidence, err := domain.NewEvidenceNode("e-r1", "proposal-1", "round-1", "snapshot", "", 1, map[string]string{"round": "1"}, round1.CreatedAt.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	round2Evidence, err := domain.NewEvidenceNode("e-r2", "proposal-1", "round-2", "snapshot", "", 1, map[string]string{"round": "2"}, round2.CreatedAt.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	// Proposal-level evidence with no RoundID is shared across rounds.
	proposalEvidence, err := domain.NewEvidenceNode("e-prop", "proposal-1", "", "proposal_level", "", 1, map[string]string{"shared": "true"}, round1.CreatedAt.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	allEvidence := []domain.EvidenceNode{*round1Evidence, *round2Evidence, *proposalEvidence}

	round1Events := BuildRoundTimeline(round1, allEvidence, DefaultTimelineOptions())
	if !ValidateTimeline(round1, round1Events) {
		t.Fatalf("round-1 timeline invalid: %#v", round1Events)
	}
	round1IDs := timelineEventIDs(round1Events)
	if !contains(round1IDs, "e-r1") || !contains(round1IDs, "e-prop") {
		t.Fatalf("round-1 should include its own evidence and shared proposal evidence: %#v", round1IDs)
	}
	if contains(round1IDs, "e-r2") {
		t.Fatalf("round-1 timeline leaked round-2 evidence: %#v", round1IDs)
	}

	round2Events := BuildRoundTimeline(round2, allEvidence, DefaultTimelineOptions())
	if !ValidateTimeline(round2, round2Events) {
		t.Fatalf("round-2 timeline invalid: %#v", round2Events)
	}
	round2IDs := timelineEventIDs(round2Events)
	if !contains(round2IDs, "e-r2") || !contains(round2IDs, "e-prop") {
		t.Fatalf("round-2 should include its own evidence and shared proposal evidence: %#v", round2IDs)
	}
	if contains(round2IDs, "e-r1") {
		t.Fatalf("round-2 timeline leaked round-1 evidence: %#v", round2IDs)
	}

	round2Digest := SummarizeTimeline(round2Events)
	if round2Digest.Total != 3 { // round_created + e-r2 + e-prop
		t.Fatalf("round-2 digest total = %d, want 3 (round-1 evidence leaked): %#v", round2Digest.Total, round2Digest)
	}
}

func timelineEventIDs(events []TimelineEvent) []string {
	ids := make([]string, 0, len(events))
	for _, e := range events {
		ids = append(ids, e.ID)
	}
	return ids
}

func contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}
