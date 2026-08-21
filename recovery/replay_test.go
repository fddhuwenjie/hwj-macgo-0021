package recovery

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"testing"
	"time"
)

// staticReader returns a fixed slice of records, mimicking a JournalReader.
type staticReader struct {
	records []Record
	err     error
}

func (s staticReader) ReadAll(ctx context.Context) ([]Record, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make([]Record, len(s.records))
	copy(out, s.records)
	return out, nil
}

// countingStore records the sequence of applied records so tests can assert
// that nothing was applied when validation should have failed.
type countingStore struct {
	applied []uint64
	failAt  map[uint64]error
}

func (s *countingStore) ApplyRecord(ctx context.Context, r Record) error {
	if err, ok := s.failAt[r.Sequence]; ok {
		return err
	}
	s.applied = append(s.applied, r.Sequence)
	return nil
}

// rec builds a valid Record with a contiguous-friendly sequence and a correct
// checksum so Validate's per-record checks pass; only sequence relationships
// are varied by callers.
func rec(seq uint64, version int) Record {
	payload := []byte(fmt.Sprintf(`payload-%d`, seq))
	return Record{
		Sequence:  seq,
		Version:   version,
		CreatedAt: time.Date(2026, 8, 21, 12, 0, int(seq), 0, time.UTC),
		Payload:   payload,
		Checksum:  crc32.Checksum(payload, crcTable),
	}
}

func TestReplayAppliesContiguousBatch(t *testing.T) {
	records := []Record{rec(1, 1), rec(2, 1), rec(3, 1)}
	store := &countingStore{}
	if err := Replay(context.Background(), staticReader{records: records}, store); err != nil {
		t.Fatalf("replay contiguous batch: %v", err)
	}
	if len(store.applied) != 3 {
		t.Fatalf("applied %d records, want 3 (seqs=%v)", len(store.applied), store.applied)
	}
}

// TestReplayRejectsSequenceGapAndAppliesNothing is the regression test for the
// reported defect: a batch with a forward sequence jump (1, 2, 5) must be
// rejected wholesale, and the store must remain untouched so derived views
// never observe a half-trusted, half-out-of-bounds projection.
func TestReplayRejectsSequenceGapAndAppliesNothing(t *testing.T) {
	records := []Record{rec(1, 1), rec(2, 1), rec(5, 1)} // gap: 2 -> 5
	store := &countingStore{}
	err := Replay(context.Background(), staticReader{records: records}, store)
	if err == nil {
		t.Fatal("replay of gapped batch returned success; want rejection")
	}
	if !errors.Is(err, ErrSequenceNonContiguous) {
		t.Fatalf("error = %v, want wrap of ErrSequenceNonContiguous", err)
	}
	if len(store.applied) != 0 {
		t.Fatalf("store applied %d records before rejecting; want 0 (applied=%v)",
			len(store.applied), store.applied)
	}
}

func TestReplayRejectsDuplicateSequenceAndAppliesNothing(t *testing.T) {
	records := []Record{rec(1, 1), rec(2, 1), rec(2, 1)} // duplicate: 2 == 2
	store := &countingStore{}
	err := Replay(context.Background(), staticReader{records: records}, store)
	if err == nil {
		t.Fatal("replay of duplicate-sequence batch returned success; want rejection")
	}
	if !errors.Is(err, ErrSequenceNonContiguous) {
		t.Fatalf("error = %v, want wrap of ErrSequenceNonContiguous", err)
	}
	if len(store.applied) != 0 {
		t.Fatalf("store applied %d records; want 0", len(store.applied))
	}
}

func TestReplayRejectsRegressionAndAppliesNothing(t *testing.T) {
	records := []Record{rec(3, 1), rec(2, 1)} // regression: 3 -> 2
	store := &countingStore{}
	err := Replay(context.Background(), staticReader{records: records}, store)
	if err == nil {
		t.Fatal("replay of regressed batch returned success; want rejection")
	}
	if !errors.Is(err, ErrSequenceNonContiguous) {
		t.Fatalf("error = %v, want wrap of ErrSequenceNonContiguous", err)
	}
	if len(store.applied) != 0 {
		t.Fatalf("store applied %d records; want 0", len(store.applied))
	}
}

func TestReplayDoesNotApplyWhenStoreWouldFail(t *testing.T) {
	// Even when the batch is contiguous, Replay must not apply a single record
	// before validating the whole batch. Here the gap is detected at the
	// validation stage, so the store's per-record failure path is irrelevant.
	records := []Record{rec(1, 1), rec(3, 1)}
	store := &countingStore{failAt: map[uint64]error{1: errors.New("boom")}}
	err := Replay(context.Background(), staticReader{records: records}, store)
	if err == nil {
		t.Fatal("replay of gapped batch returned success; want rejection")
	}
	if len(store.applied) != 0 {
		t.Fatalf("store applied %d records before validation rejection; want 0", len(store.applied))
	}
}

func TestValidateEmptyBatch(t *testing.T) {
	if err := Validate(nil); err != nil {
		t.Fatalf("validate empty batch: %v", err)
	}
	if err := Validate([]Record{}); err != nil {
		t.Fatalf("validate empty batch: %v", err)
	}
}

func TestValidateRejectsBadChecksum(t *testing.T) {
	r := rec(1, 1)
	r.Checksum ^= 0xFFFFFFFF // corrupt the checksum
	if err := Validate([]Record{r}); err == nil {
		t.Fatal("validate accepted bad checksum")
	}
}

func TestValidateRejectsZeroCreatedAt(t *testing.T) {
	r := rec(1, 1)
	r.CreatedAt = time.Time{}
	if err := Validate([]Record{r}); err == nil {
		t.Fatal("validate accepted zero creation time")
	}
}

func TestReplayRejectsNilDependencies(t *testing.T) {
	if err := Replay(context.Background(), nil, &countingStore{}); err == nil {
		t.Fatal("replay with nil reader should fail")
	}
	if err := Replay(context.Background(), staticReader{}, nil); err == nil {
		t.Fatal("replay with nil store should fail")
	}
}
