package journal

import (
	"context"
	"errors"
	"io"
	"testing"
)

// failingWriter returns err on Write but reports len(p) written, simulating a
// low-level write that rejected the record (e.g. disk full / broken pipe).
type failingWriter struct{ err error }

func (f *failingWriter) Write(p []byte) (int, error) { return len(p), f.err }

// TestAppendDoesNotAdvanceSeqOnWriteFailure is the regression guard for the
// atomic-write boundary: a failed write must not advance the sequence number.
// If it did, the next successful append would write under the next number,
// leaving a gap in the journal.
func TestAppendDoesNotAdvanceSeqOnWriteFailure(t *testing.T) {
	werr := errors.New("disk full")
	w := NewWriter(&failingWriter{err: werr}, 1, 42)

	if _, err := w.Append(context.Background(), []byte("payload-1")); !errors.Is(err, werr) {
		t.Fatalf("append err = %v, want %v", err, werr)
	}
	if got := w.NextSeq(); got != 42 {
		t.Fatalf("seq after failed append = %d, want 42 (must not advance)", got)
	}
}

// TestAppendReusesSeqAfterFailure ensures the next successful append after a
// failed one writes under the same sequence number rather than skipping it. It
// models recovery: the failed writer's sequence is handed to a fresh writer over
// a working sink, which is how the journal resumes after restart.
func TestAppendReusesSeqAfterFailure(t *testing.T) {
	failing := NewWriter(&failingWriter{err: errors.New("transient")}, 1, 100)
	if _, err := failing.Append(context.Background(), []byte("first")); err == nil {
		t.Fatal("first append: want error, got nil")
	}
	if got := failing.NextSeq(); got != 100 {
		t.Fatalf("seq after failure = %d, want 100", got)
	}

	// A new writer resumed at the same sequence must take 100, not 101.
	resumed := NewWriter(nopSyncWriter{t: t}, 1, failing.NextSeq())
	rec, err := resumed.Append(context.Background(), []byte("first"))
	if err != nil {
		t.Fatalf("second append: %v", err)
	}
	if rec.Seq != 100 {
		t.Fatalf("reused seq = %d, want 100 (no gap)", rec.Seq)
	}
	if got := resumed.NextSeq(); got != 101 {
		t.Fatalf("seq after successful append = %d, want 101", got)
	}
}

// nopSyncWriter accepts writes and, when t is set, asserts they are non-empty so
// a regression that skipped writing entirely would surface.
type nopSyncWriter struct{ t *testing.T }

func (n nopSyncWriter) Write(p []byte) (int, error) {
	if n.t != nil && len(p) == 0 {
		n.t.Fatalf("nopSyncWriter: empty write")
	}
	return len(p), nil
}

// Ensure io is referenced for the interface implemented by the test writers.
var _ io.Writer = (*failingWriter)(nil)
var _ io.Writer = nopSyncWriter{}
