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

// TestBuildRoundTimelineDoesNotAliasEvidencePayload reproduces the read-model
// conversion aliasing bug: a caller that edits a returned event's Details must
// not write back into the source EvidenceNode payload and invalidate its hash.
func TestBuildRoundTimelineDoesNotAliasEvidencePayload(t *testing.T) {
	round := testRound(t)
	at := round.CreatedAt.Add(time.Minute)
	evidence, err := domain.NewEvidenceNode("e-1", "proposal-1", "round-1", "snapshot", "",
		1, map[string]string{"ok": "true", "stage": "frozen"}, at)
	if err != nil {
		t.Fatal(err)
	}
	storedHash := evidence.Hash
	nodes := []domain.EvidenceNode{*evidence}

	events := BuildRoundTimeline(round, nodes, DefaultTimelineOptions())
	var evEvent *TimelineEvent
	for i := range events {
		if events[i].Kind == TimelineEvidence {
			evEvent = &events[i]
			break
		}
	}
	if evEvent == nil {
		t.Fatalf("no evidence event: %#v", events)
	}
	if evEvent.Details["ok"] != "true" {
		t.Fatalf("details before mutation = %#v", evEvent.Details)
	}
	// Edit the returned event's details; this must not reach the source node.
	evEvent.Details["ok"] = "tampered"
	evEvent.Details["injected"] = "yes"

	if nodes[0].Payload["ok"] != "true" {
		t.Fatalf("timeline aliased source payload: node = %#v", nodes[0].Payload)
	}
	if _, ok := nodes[0].Payload["injected"]; ok {
		t.Fatalf("timeline aliased source payload: injected key survived = %#v", nodes[0].Payload)
	}
	if nodes[0].Hash != storedHash || !nodes[0].Verify() {
		t.Fatalf("evidence hash invalidated by timeline: stored=%s got=%s verify=%v",
			storedHash, nodes[0].Hash, nodes[0].Verify())
	}
}
