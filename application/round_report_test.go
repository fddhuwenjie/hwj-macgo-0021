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
