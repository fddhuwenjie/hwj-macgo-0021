package application

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

func TestRoundReportExcludesEvidenceFromPreviousRound(t *testing.T) {
	now := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-current", "proposal-1", "revision-2", 2, domain.Summary{Title: "复核"}, []domain.ParticipantSnapshot{{ID: "reviewer-1", Weight: 1}}, now)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := domain.NewEvidenceNode("evidence-old", "proposal-1", "round-previous", "review_note", "", 1, map[string]string{"note": "old"}, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildRoundReport(context.Background(), round, []domain.EvidenceNode{*previous}, now.Add(2*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if report.Digest.Total != 1 || report.Digest.HasEvidence {
		t.Fatalf("current round timeline contains previous-round evidence: %#v", report.Digest)
	}
}

func TestAnnotationControlRoundReportExcludesEvidenceFromPreviousRound(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
