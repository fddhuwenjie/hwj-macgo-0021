package application

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

func TestBuildRoundReportHonorsContextAndCopiesTimeline(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	decision, err := domain.NewDecision("d-1", "round-1", "p1", domain.DecisionApprove, "idem-1", nil, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	round.Decisions = append(round.Decisions, *decision)
	report, err := BuildRoundReport(context.Background(), round, nil, now.Add(2*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !report.Validate() || report.Health.QuorumMet != true || report.Digest.Total != 2 {
		t.Fatalf("report = %#v", report)
	}
	page, err := report.PageTimeline(1, 1)
	if err != nil || page.Page.Total != 2 || len(page.Items) != 1 {
		t.Fatalf("page = %#v err=%v", page, err)
	}
	copyReport := report.DeepCopy()
	copyReport.Timeline[0].ID = "changed"
	if report.Timeline[0].ID == "changed" {
		t.Fatal("deep copy leaked timeline mutation")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := BuildRoundReport(cancelled, round, nil, now, DefaultRoundReportOptions()); err == nil {
		t.Fatal("cancelled context should stop report generation")
	}
}

// TestBuildRoundReportIsolatesEvidenceAcrossRounds reproduces the second-round
// approval report leaking first-round evidence. A proposal enters a second
// approval round; round-2's report must contain only round-2's timeline
// (round_created + round-2's own evidence/decisions), never round-1's
// evidence, even though both rounds share proposal-1. The decision statistics
// of the current round must stay unchanged.
func TestBuildRoundReportIsolatesEvidenceAcrossRounds(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round1, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	round2, err := domain.NewRound("round-2", "proposal-1", "revision-2", 2, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now.Add(time.Hour)}}, now.Add(time.Hour))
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
	allEvidence := []domain.EvidenceNode{*round1Evidence, *round2Evidence}

	// Round-2 carries no decisions yet; its report must reflect exactly one
	// round_created event plus its own evidence, and must not carry round-1's
	// evidence.
	report, err := BuildRoundReport(context.Background(), round2, allEvidence, round2.CreatedAt.Add(2*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !report.Validate() {
		t.Fatalf("round-2 report invalid: %#v", report)
	}
	if report.Digest.Total != 2 {
		t.Fatalf("round-2 digest total = %d, want 2 (round-1 evidence leaked): %#v", report.Digest.Total, report.Digest)
	}
	seen := make(map[string]bool, len(report.Timeline))
	for _, event := range report.Timeline {
		seen[event.ID] = true
	}
	if !seen["round-2"] || !seen["e-r2"] {
		t.Fatalf("round-2 timeline missing expected events: %#v", seen)
	}
	if seen["e-r1"] {
		t.Fatalf("round-2 report leaked round-1 evidence e-r1: %#v", seen)
	}
	// Decision statistics for the current round are untouched: no decisions,
	// still pending, no quorum.
	if report.Health.DecidedCount != 0 || report.Health.PendingCount != 1 || report.Health.QuorumMet {
		t.Fatalf("round-2 health changed: %#v", report.Health)
	}

	// Round-1's own report still contains its evidence (no false negatives).
	round1Report, err := BuildRoundReport(context.Background(), round1, allEvidence, round1.CreatedAt.Add(2*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !round1Report.Validate() || round1Report.Digest.Total != 2 {
		t.Fatalf("round-1 report = %#v", round1Report)
	}
	hasRound1Evidence := false
	for _, event := range round1Report.Timeline {
		if event.ID == "e-r1" {
			hasRound1Evidence = true
		}
		if event.ID == "e-r2" {
			t.Fatalf("round-1 report leaked round-2 evidence: %#v", round1Report.Timeline)
		}
	}
	if !hasRound1Evidence {
		t.Fatalf("round-1 report lost its own evidence: %#v", round1Report.Timeline)
	}
}
