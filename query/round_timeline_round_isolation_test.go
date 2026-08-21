package query

import (
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestBuildRoundTimelineRejectsEvidenceFromOtherRound reproduces the reported
// read-model defect: when the same proposal opens two approval rounds, building
// the timeline for round one must not pull in round two's evidence, even when
// the caller hands the builder a proposal-scoped slice that contains both.
//
// Before the fix, BuildRoundTimeline matched evidence by ProposalID only, so
// round two's evidence leaked into round one's timeline.
func TestBuildRoundTimelineRejectsEvidenceFromOtherRound(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)

	roundOne, err := domain.NewRound(
		"round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{{ID: "p1", Name: "Alice", Role: "owner", Weight: 1, JoinedAt: now}},
		now,
	)
	if err != nil {
		t.Fatalf("new round one: %v", err)
	}
	roundTwo, err := domain.NewRound(
		"round-2", "proposal-1", "revision-2", 2, domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{{ID: "p1", Name: "Alice", Role: "owner", Weight: 1, JoinedAt: now.Add(time.Hour)}},
		now.Add(time.Hour),
	)
	if err != nil {
		t.Fatalf("new round two: %v", err)
	}

	evidenceOne, err := domain.NewEvidenceNode(
		"e-r1-1", "proposal-1", "round-1", "snapshot", "", 1,
		map[string]string{"round": "1"}, now.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("new round1 evidence: %v", err)
	}
	evidenceTwo, err := domain.NewEvidenceNode(
		"e-r2-1", "proposal-1", "round-2", "snapshot", "", 1,
		map[string]string{"round": "2"}, now.Add(2*time.Hour),
	)
	if err != nil {
		t.Fatalf("new round2 evidence: %v", err)
	}

	// A caller that fetched the whole proposal's evidence (both rounds) and
	// built round one's timeline. Round two's evidence must be excluded.
	allEvidence := []domain.EvidenceNode{*evidenceOne, *evidenceTwo}

	roundOneEvents := BuildRoundTimeline(roundOne, allEvidence, DefaultTimelineOptions())
	if !ValidateTimeline(roundOne, roundOneEvents) {
		t.Fatalf("round one timeline invalid: %#v", roundOneEvents)
	}
	var roundOneEvidenceIDs []string
	for _, ev := range roundOneEvents {
		if ev.Kind == TimelineEvidence {
			roundOneEvidenceIDs = append(roundOneEvidenceIDs, ev.ID)
		}
	}
	if len(roundOneEvidenceIDs) != 1 || roundOneEvidenceIDs[0] != "e-r1-1" {
		t.Fatalf("round one evidence = %#v, want [e-r1-1] (round two evidence leaked before fix)", roundOneEvidenceIDs)
	}

	// Symmetrically, round two must only carry its own evidence.
	roundTwoEvents := BuildRoundTimeline(roundTwo, allEvidence, DefaultTimelineOptions())
	if !ValidateTimeline(roundTwo, roundTwoEvents) {
		t.Fatalf("round two timeline invalid: %#v", roundTwoEvents)
	}
	var roundTwoEvidenceIDs []string
	for _, ev := range roundTwoEvents {
		if ev.Kind == TimelineEvidence {
			roundTwoEvidenceIDs = append(roundTwoEvidenceIDs, ev.ID)
		}
	}
	if len(roundTwoEvidenceIDs) != 1 || roundTwoEvidenceIDs[0] != "e-r2-1" {
		t.Fatalf("round two evidence = %#v, want [e-r2-1]", roundTwoEvidenceIDs)
	}
}

// TestBuildRoundTimelineLegacyProposalScopedEvidenceStillRenders covers callers
// that produce evidence nodes without a RoundID (legacy/proposal-scoped). The
// read model falls back to the proposal match so existing data still renders,
// but once a RoundID is present it is authoritative and overrides the proposal.
func TestBuildRoundTimelineLegacyProposalScopedEvidenceStillRenders(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound(
		"round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{{ID: "p1", Name: "Alice", Role: "owner", Weight: 1, JoinedAt: now}},
		now,
	)
	if err != nil {
		t.Fatalf("new round: %v", err)
	}
	// Legacy node with no RoundID, matching proposal only.
	legacy, err := domain.NewEvidenceNode(
		"e-legacy", "proposal-1", "", "snapshot", "", 1, nil, now.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("new legacy evidence: %v", err)
	}
	events := BuildRoundTimeline(round, []domain.EvidenceNode{*legacy}, DefaultTimelineOptions())
	var count int
	for _, ev := range events {
		if ev.Kind == TimelineEvidence {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("legacy evidence count = %d, want 1", count)
	}

	// A node whose RoundID is set but differs from the round must be rejected
	// even though it shares the proposal id.
	other, err := domain.NewEvidenceNode(
		"e-other", "proposal-1", "round-2", "snapshot", "", 1, nil, now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatalf("new other evidence: %v", err)
	}
	events = BuildRoundTimeline(round, []domain.EvidenceNode{*other}, DefaultTimelineOptions())
	for _, ev := range events {
		if ev.Kind == TimelineEvidence {
			t.Fatalf("round-2 evidence must not render in round-1 timeline: %#v", ev)
		}
	}
}
