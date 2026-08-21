package application

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestBuildRoundReportFromCopiedRoundPreservesOwnership reproduces the
// cross-entity ownership pollution: an approval round that already carries a
// decision is copied defensively, then a report is built from the copy. Before
// the fix, Round.DeepCopy() re-attributed each decision to the proposal
// identifier, and BuildRoundHealth then accepted that proposal identifier as a
// valid round owner, so the copy falsely showed approval complete. After the
// fix the copy preserves the round association and the report matches reality.
func TestBuildRoundReportFromCopiedRoundPreservesOwnership(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound(
		"round-1", "proposal-1", "revision-1", 1,
		domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{
			{ID: "p1", Weight: 3, JoinedAt: now},
			{ID: "p2", Weight: 1, JoinedAt: now},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Only p1 has decided; p2 is still pending, so the round is NOT complete.
	d1, err := domain.NewDecision("d-1", "round-1", "p1", domain.DecisionApprove, "idem-1", nil, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := round.AddDecision(*d1, now.Add(2 * time.Minute)); err != nil {
		t.Fatalf("AddDecision: %v", err)
	}

	// The defensive copy is the surface where ownership used to leak.
	copied := round.DeepCopy()
	for _, d := range copied.Decisions {
		if d.RoundID == copied.ProposalID {
			t.Fatalf("decision %q RoundID = proposal id %q after DeepCopy; ownership must stay on the round", d.ID, d.RoundID)
		}
		if d.RoundID != copied.ID {
			t.Fatalf("decision %q RoundID = %q after DeepCopy, want round id %q", d.ID, d.RoundID, copied.ID)
		}
	}

	report, err := BuildRoundReport(context.Background(), copied, nil, now.Add(3*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatalf("BuildRoundReport: %v", err)
	}
	if !report.Validate() {
		t.Fatalf("report should validate: %#v", report)
	}
	// Reality: one decided (p1), one pending (p2). The copy must not flip this.
	if report.Health.AllParticipantsDone {
		t.Fatalf("health falsely reports all participants done on the copied round: %#v", report.Health)
	}
	if report.Health.DecidedCount != 1 || report.Health.PendingCount != 1 {
		t.Fatalf("health counts = decided %d / pending %d, want 1 / 1", report.Health.DecidedCount, report.Health.PendingCount)
	}
	if report.Health.InvalidDecisionIDs != nil {
		t.Fatalf("the round-owned decision on the copy must be valid, got invalid = %#v", report.Health.InvalidDecisionIDs)
	}
	if len(report.Timeline) == 0 {
		t.Fatalf("timeline should still contain the round-owned decision on the copy")
	}
	for _, e := range report.Timeline {
		if e.Kind == "decision" && e.ID == "d-1" && e.RoundID != copied.ID {
			t.Fatalf("timeline event for d-1 has RoundID %q, want %q", e.RoundID, copied.ID)
		}
	}
}
