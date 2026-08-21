package application

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestBuildRoundReportDigestByKindSumsToTotal reproduces the exact shape from
// the bug report: two decisions and two pieces of evidence in one round. The
// timeline total is five, so the digest must record every event under its
// kind (decision:2, evidence:2, round:1) and the self-check must accept it.
func TestBuildRoundReportDigestByKindSumsToTotal(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{
			{ID: "p1", Weight: 1, JoinedAt: now},
			{ID: "p2", Weight: 1, JoinedAt: now},
		}, now)
	if err != nil {
		t.Fatal(err)
	}
	at := now.Add(time.Minute)
	for _, id := range []string{"d-1", "d-2"} {
		decision, err := domain.NewDecision(id, "round-1", id[2:], domain.DecisionApprove, id, nil, at)
		if err != nil {
			t.Fatal(err)
		}
		round.Decisions = append(round.Decisions, *decision)
	}
	e1, err := domain.NewEvidenceNode("e-1", "proposal-1", "round-1", "snapshot", "", 1, map[string]string{"ok": "true"}, at)
	if err != nil {
		t.Fatal(err)
	}
	e2, err := domain.NewEvidenceNode("e-2", "proposal-1", "round-1", "snapshot", "", 2, map[string]string{"ok": "false"}, at)
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildRoundReport(context.Background(), round, []domain.EvidenceNode{*e1, *e2}, now.Add(2*time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	if report.Digest.Total != 5 {
		t.Fatalf("Digest.Total = %d, want 5", report.Digest.Total)
	}
	if got := report.Digest.ByKind["decision"]; got != 2 {
		t.Fatalf("decision count = %d, want 2", got)
	}
	if got := report.Digest.ByKind["evidence"]; got != 2 {
		t.Fatalf("evidence count = %d, want 2", got)
	}
	if got := report.Digest.ByKind["round"]; got != 1 {
		t.Fatalf("round count = %d, want 1", got)
	}
	if !report.Validate() {
		t.Fatalf("report self-check should pass when ByKind sums to Total: %#v", report.Digest)
	}
}

// TestRoundReportValidateRejectsDivergentDigest guards the contract: if a
// stored digest no longer matches the re-derived one, the self-check must
// fail rather than silently return valid.
func TestRoundReportValidateRejectsDivergentDigest(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"},
		[]domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildRoundReport(context.Background(), round, nil, now.Add(time.Minute), DefaultRoundReportOptions())
	if err != nil {
		t.Fatal(err)
	}
	// Tamper the per-kind tally so it no longer sums to Total. Validate must
	// catch the divergence instead of returning valid.
	report.Digest.ByKind["decision"] = 0
	if report.Validate() {
		t.Fatal("Validate must fail when digest ByKind diverges from timeline")
	}
}
