package query

import (
	"testing"
	"time"
)

// fiveTimelineEvents builds a stable-sorted timeline of exactly five events.
// They are intentionally given distinct timestamps so the stable order is the
// insertion order [r, e1, e2, d1, d2]; pagination must preserve that order with
// no gaps.
func fiveTimelineEvents(t *testing.T) []TimelineEvent {
	t.Helper()
	base := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	return []TimelineEvent{
		{ID: "round-1", RoundID: "round-1", Kind: TimelineRound, Action: "round_created", At: base.Add(0 * time.Minute)},
		{ID: "ev-1", RoundID: "round-1", Kind: TimelineEvidence, Action: "evidence_recorded", Sequence: 1, At: base.Add(1 * time.Minute)},
		{ID: "ev-2", RoundID: "round-1", Kind: TimelineEvidence, Action: "evidence_recorded", Sequence: 2, At: base.Add(2 * time.Minute)},
		{ID: "dec-1", RoundID: "round-1", Kind: TimelineDecision, Action: "decision_recorded", At: base.Add(3 * time.Minute)},
		{ID: "dec-2", RoundID: "round-1", Kind: TimelineDecision, Action: "decision_recorded", At: base.Add(4 * time.Minute)},
	}
}

// TestPaginateTotalReflectsFullCollection pins the contract that the reported
// Total is the size of the whole stable-sorted collection, not the number of
// items remaining after the page cursor. This is what makes pagination
// recoverable: the client learns the true size on page 1 and can keep paging
// until the end without a shrinking window hiding events.
func TestPaginateTotalReflectsFullCollection(t *testing.T) {
	events := fiveTimelineEvents(t)
	const total = 5

	// Page 2 must still report the full collection length.
	page2, err := Paginate(events, 2, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page2.Page.Total != total {
		t.Fatalf("page 2 Total = %d, want %d (full timeline, not remaining window)", page2.Page.Total, total)
	}
	if page2.Page.Returned != 2 {
		t.Fatalf("page 2 Returned = %d, want 2", page2.Page.Returned)
	}
	if len(page2.Items) != 2 {
		t.Fatalf("page 2 returned %d items, want 2", len(page2.Items))
	}
}

// TestPaginateAppliesOffsetOnceReconstructsFullTimeline walks every page of a
// five-event timeline with pageSize 2 and asserts that concatenating the page
// items reproduces the original sequence with no missing event. Before the fix
// the application layer pre-truncated by (page-1) events and the query layer
// then re-applied (page-1)*pageSize, which dropped the middle events and left
// an unrecoverable gap.
func TestPaginateAppliesOffsetOnceReconstructsFullTimeline(t *testing.T) {
	events := fiveTimelineEvents(t)
	const pageSize = 2

	reconstructed := make([]TimelineEvent, 0, len(events))
	seenTotal := -1
	for page := 1; ; page++ {
		paged, err := Paginate(events, page, pageSize)
		if err != nil {
			t.Fatalf("page %d: unexpected error: %v", page, err)
		}
		// Total must be identical on every page: it is the full timeline size.
		if paged.Page.Total != len(events) {
			t.Fatalf("page %d Total = %d, want %d on every page", page, paged.Page.Total, len(events))
		}
		if seenTotal == -1 {
			seenTotal = paged.Page.Total
		} else if paged.Page.Total != seenTotal {
			t.Fatalf("page %d Total = %d, want stable %d across pages", page, paged.Page.Total, seenTotal)
		}
		if len(paged.Items) == 0 {
			break
		}
		reconstructed = append(reconstructed, paged.Items...)
		if len(paged.Items) < pageSize {
			break
		}
	}

	if len(reconstructed) != len(events) {
		t.Fatalf("reconstructed %d events, want %d (timeline has a gap)", len(reconstructed), len(events))
	}
	for i := range events {
		if reconstructed[i].ID != events[i].ID {
			t.Fatalf("event %d = %q, want %q (offset applied twice, middle event dropped)", i, reconstructed[i].ID, events[i].ID)
		}
	}
}

// TestPaginateBeyondEndReturnsEmptyWithoutShrinkingTotal checks that paging
// past the last item returns no items while Total still describes the full
// collection. Previously Total collapsed to the remaining-window length and
// could even report 0 for an out-of-range page.
func TestPaginateBeyondEndReturnsEmptyWithoutShrinkingTotal(t *testing.T) {
	events := fiveTimelineEvents(t)

	over, err := Paginate(events, 10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if over.Page.Total != len(events) {
		t.Fatalf("out-of-range page Total = %d, want %d", over.Page.Total, len(events))
	}
	if len(over.Items) != 0 {
		t.Fatalf("out-of-range page returned %d items, want 0", len(over.Items))
	}
	if over.Page.Returned != 0 {
		t.Fatalf("out-of-range page Returned = %d, want 0", over.Page.Returned)
	}
}
