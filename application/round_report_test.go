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

// TestPageTimelineAppliesOffsetOnceAndKeepsFullTotal reproduces the bug where
// requesting the second page of a five-event timeline (pageSize 2) skipped the
// middle events and reported a Total that shrank to the remaining window. The
// page offset must be applied exactly once, in the query layer, and Total must
// always equal the full stable-sorted timeline length.
func TestPageTimelineAppliesOffsetOnceAndKeepsFullTotal(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound(
		"round-1", "proposal-1", "revision-1", 1,
		domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	// 1 round-created event + 2 evidence nodes + 2 decisions = 5 stable events.
	evidence := []domain.EvidenceNode{
		mustEvidence(t, "e-1", "round-1", 1, now.Add(1*time.Minute)),
		mustEvidence(t, "e-2", "round-1", 2, now.Add(2*time.Minute)),
	}
	round.Decisions = append(round.Decisions,
		mustDecision(t, "d-1", "p1", domain.DecisionApprove, now.Add(3*time.Minute)),
		mustDecision(t, "d-2", "p1", domain.DecisionRequestChanges, now.Add(4*time.Minute)),
	)

	report, err := BuildRoundReport(context.Background(), round, evidence, now.Add(5*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Timeline) != 5 {
		t.Fatalf("timeline has %d events, want 5", len(report.Timeline))
	}
	wantIDs := make([]string, len(report.Timeline))
	for i, ev := range report.Timeline {
		wantIDs[i] = ev.ID
	}

	// Page 2 must not skip the middle event and must keep Total at 5.
	page2, err := report.PageTimeline(2, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page2.Page.Total != 5 {
		t.Fatalf("page 2 Total = %d, want 5 (full timeline, not remaining window)", page2.Page.Total)
	}
	if len(page2.Items) != 2 || page2.Items[0].ID != wantIDs[2] || page2.Items[1].ID != wantIDs[3] {
		t.Fatalf("page 2 = %#v, want events %q,%q", page2.Items, wantIDs[2], wantIDs[3])
	}

	// Walk every page and assert the concatenation reconstructs the full
	// timeline with no gap (offset consumed only once).
	reconstructed := make([]string, 0, len(wantIDs))
	for page := 1; page <= 3; page++ {
		paged, err := report.PageTimeline(page, 2)
		if err != nil {
			t.Fatalf("page %d: unexpected error: %v", page, err)
		}
		if paged.Page.Total != 5 {
			t.Fatalf("page %d Total = %d, want 5 on every page", page, paged.Page.Total)
		}
		for _, ev := range paged.Items {
			reconstructed = append(reconstructed, ev.ID)
		}
	}
	if len(reconstructed) != len(wantIDs) {
		t.Fatalf("reconstructed %d events, want %d (timeline has a gap)", len(reconstructed), len(wantIDs))
	}
	for i := range wantIDs {
		if reconstructed[i] != wantIDs[i] {
			t.Fatalf("event %d = %q, want %q (offset applied twice, middle event dropped)", i, reconstructed[i], wantIDs[i])
		}
	}
}

func mustEvidence(t *testing.T, id, roundID string, seq int, at time.Time) domain.EvidenceNode {
	t.Helper()
	node, err := domain.NewEvidenceNode(id, "proposal-1", roundID, "snapshot", "", seq, map[string]string{"ok": "true"}, at)
	if err != nil {
		t.Fatal(err)
	}
	return *node
}

func mustDecision(t *testing.T, id, participant string, verdict domain.DecisionVerdict, at time.Time) domain.Decision {
	t.Helper()
	decision, err := domain.NewDecision(id, "round-1", participant, verdict, id, nil, at)
	if err != nil {
		t.Fatal(err)
	}
	return *decision
}
