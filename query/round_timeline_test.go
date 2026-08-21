package query

import (
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestSummarizeTimelineByKindSumsToTotal pins the contract from the bug report:
// a round with two decisions and two pieces of evidence must keep Total == 5
// and ByKind must sum to 5, not 3. Before the fix the dedup-by-kind gate
// capped every kind at one.
func TestSummarizeTimelineByKindSumsToTotal(t *testing.T) {
	round := testRound(t)
	at := round.CreatedAt.Add(time.Minute)
	round.Decisions = []domain.Decision{
		decision(t, "d-1", "p1", domain.DecisionApprove, at),
		decision(t, "d-2", "p2", domain.DecisionApprove, at),
	}
	e1, err := domain.NewEvidenceNode("e-1", "proposal-1", "round-1", "snapshot", "", 1, map[string]string{"ok": "true"}, at)
	if err != nil {
		t.Fatal(err)
	}
	e2, err := domain.NewEvidenceNode("e-2", "proposal-1", "round-1", "snapshot", "", 2, map[string]string{"ok": "false"}, at)
	if err != nil {
		t.Fatal(err)
	}
	events := BuildRoundTimeline(round, []domain.EvidenceNode{*e1, *e2}, DefaultTimelineOptions())
	if len(events) != 5 {
		t.Fatalf("timeline len = %d, want 5", len(events))
	}
	digest := SummarizeTimeline(events)
	if digest.Total != 5 {
		t.Fatalf("Total = %d, want 5", digest.Total)
	}
	if got := digest.ByKind[string(TimelineRound)]; got != 1 {
		t.Fatalf("round count = %d, want 1", got)
	}
	if got := digest.ByKind[string(TimelineEvidence)]; got != 2 {
		t.Fatalf("evidence count = %d, want 2", got)
	}
	if got := digest.ByKind[string(TimelineDecision)]; got != 2 {
		t.Fatalf("decision count = %d, want 2", got)
	}
	if !digest.HasEvidence || !digest.HasDecision {
		t.Fatalf("presence flags wrong: %#v", digest)
	}
	if !digest.Validate() {
		t.Fatalf("digest should validate: %#v", digest)
	}
}

func TestTimelineDigestValidateRejectsDivergentByKind(t *testing.T) {
	// Per-kind counts that no longer sum to Total must invalidate the digest,
	// so RoundReport.Validate can never accept a stale summary again.
	leaks := TimelineDigest{Total: 5, ByKind: map[string]int{
		string(TimelineRound):    1,
		string(TimelineEvidence): 1,
		string(TimelineDecision): 1,
	}}
	if leaks.Validate() {
		t.Fatal("digest with ByKind summing to 3 should not validate when Total is 5")
	}
	if (TimelineDigest{Total: 2, ByKind: map[string]int{string(TimelineDecision): -1, string(TimelineRound): 3}}).Validate() {
		t.Fatal("negative or mismatched counts should not validate")
	}
	if !(TimelineDigest{Total: 0, ByKind: map[string]int{}}).Validate() {
		t.Fatal("empty digest should validate")
	}
}

func TestTimelineDigestEqualIsValueBased(t *testing.T) {
	a := TimelineDigest{Total: 2, ByKind: map[string]int{string(TimelineDecision): 2}, HasDecision: true}
	// A separately-allocated map with the same contents must compare equal:
	// Equal compares values, so it must not rely on map identity (==).
	b := TimelineDigest{Total: 2, ByKind: map[string]int{string(TimelineDecision): 2}, HasDecision: true}
	if !a.Equal(b) {
		t.Fatal("digests with equal contents must be equal")
	}
	// Diverging a per-kind count on the independent copy must break equality.
	b.ByKind[string(TimelineDecision)] = 99
	if a.ByKind[string(TimelineDecision)] != 2 {
		t.Fatalf("independent copy leaked into original: %#v", a)
	}
	if a.Equal(b) {
		t.Fatal("divergent counts must not be equal")
	}
	if a.Equal(TimelineDigest{Total: 1, ByKind: map[string]int{}}) {
		t.Fatal("different totals must not be equal")
	}
}
