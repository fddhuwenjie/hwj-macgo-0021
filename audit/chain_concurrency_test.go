package audit

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

// TestAppendConcurrentNoFork is the regression test for the concurrency bug
// where two concurrent appenders both observed the same PrevHash during the
// gap between the read critical section and the write critical section, then
// each appended an event forking from that one hash. Verify() would then
// return ErrChainBroken because a later event's PrevHash did not equal the
// previous event's Hash, and the tail pointer lagged so events appeared
// briefly missing.
//
// With the fix, Append advances seq, PrevHash, the appended event and lastHash
// in a single critical section, so the chain stays linear under concurrency.
func TestAppendConcurrentNoFork(t *testing.T) {
	const goroutines = 64
	const perGoroutine = 50

	c := NewChain()

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				if _, err := c.Append(context.Background(),
					fmt.Sprintf("actor-%d", g),
					"submit",
					"proposal",
					fmt.Sprintf("p-%d-%d", g, i),
					nil,
				); err != nil {
					t.Errorf("Append failed: %v", err)
					return
				}
			}
		}(g)
	}
	wg.Wait()

	want := goroutines * perGoroutine
	events := c.Events()
	if got := len(events); got != want {
		t.Fatalf("event count = %d, want %d (events briefly missing / lost)", got, want)
	}

	// The chain must verify: no forked PrevHash, no broken hash, tail matches.
	if err := c.Verify(); err != nil {
		t.Fatalf("chain verification failed after concurrent appends: %v", err)
	}

	// Every event is reachable by following the hash links from head to tail.
	// This exercises the structure Verify() asserts and guards against future
	// regressions that re-split the critical section.
	for i := 1; i < len(events); i++ {
		if events[i].PrevHash != events[i-1].Hash {
			t.Fatalf("event %d forked from wrong predecessor: prev_hash mismatch", i)
		}
		if events[i].Sequence != events[i-1].Sequence+1 {
			t.Fatalf("event %d has non-contiguous sequence: %d -> %d",
				i, events[i-1].Sequence, events[i].Sequence)
		}
	}
	if events[len(events)-1].Hash != c.LastHash() {
		t.Fatalf("tail pointer does not match last event hash")
	}
}

// TestAppendSequenceStrictlyIncreasing confirms that under heavy concurrency
// the sequence numbers form a strict 1..N sequence with no gaps or duplicates.
func TestAppendSequenceStrictlyIncreasing(t *testing.T) {
	const n = 500
	c := NewChain()

	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, _ = c.Append(context.Background(), "a", "submit", "proposal", "p", nil)
		}()
	}
	wg.Wait()

	events := c.Events()
	seen := make(map[uint64]bool, len(events))
	for i, e := range events {
		if e.Sequence == 0 || e.Sequence > uint64(len(events)) {
			t.Fatalf("event %d has out-of-range sequence %d", i, e.Sequence)
		}
		if seen[e.Sequence] {
			t.Fatalf("sequence %d duplicated", e.Sequence)
		}
		seen[e.Sequence] = true
	}
	if len(seen) != n {
		t.Fatalf("distinct sequences = %d, want %d", len(seen), n)
	}
	if err := c.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
}
