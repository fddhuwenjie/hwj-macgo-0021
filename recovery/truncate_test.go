package recovery

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeJournal builds a journal file at path containing the concatenation of all
// bytes slices (each already an encoded record or trailing fragment).
func writeJournal(t *testing.T, path string, parts ...[]byte) {
	t.Helper()
	var raw []byte
	for _, p := range parts {
		raw = append(raw, p...)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write journal: %v", err)
	}
}

func mustMarshal(t *testing.T, r Record) []byte {
	t.Helper()
	b, err := MarshalRecord(r)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func rec(seq uint64, payload string) Record {
	return Record{
		Sequence:  seq,
		Version:   1,
		CreatedAt: time.Unix(0, int64(seq)).UTC(),
		Payload:   []byte(payload),
	}
}

// TestTruncateTailPreservesCompleteJournal is the regression guard for the bug
// where a fully-valid journal had its last record's checksum tail chopped off,
// corrupting a record that was complete on disk.
func TestTruncateTailPreservesCompleteJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.log")
	a := mustMarshal(t, rec(1, "alpha"))
	b := mustMarshal(t, rec(2, "beta"))
	writeJournal(t, path, a, b)

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := TruncateTail(context.Background(), path); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("complete journal was modified: after=%d before=%d (must be byte-identical)", len(after), len(before))
	}
	if string(after) != string(before) {
		t.Fatalf("complete journal content changed")
	}

	// And it must still decode cleanly with no records lost.
	records, n, err := UnmarshalAll(after)
	if err != nil {
		t.Fatalf("unmarshal after truncate: %v", err)
	}
	if n != len(after) {
		t.Fatalf("consumed = %d, want %d", n, len(after))
	}
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
}

// TestTruncateTailDropsTornTail verifies that a partial trailing record (the
// result of a failed write) is truncated back to the last valid boundary, and
// that the surviving journal parses cleanly with the last complete record intact.
func TestTruncateTailDropsTornTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.log")
	a := mustMarshal(t, rec(1, "alpha"))
	b := mustMarshal(t, rec(2, "beta"))
	torn := append([]byte(recordMagic), 0xAA, 0xBB, 0xCC, 0xDD) // incomplete header
	writeJournal(t, path, a, b, torn)

	if err := TruncateTail(context.Background(), path); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := len(a) + len(b)
	if len(after) != want {
		t.Fatalf("after truncate len=%d, want %d (last complete record intact)", len(after), want)
	}

	// The surviving tail (record b) must still decode: its full bytes are present.
	records, n, err := UnmarshalAll(after)
	if err != nil {
		t.Fatalf("unmarshal after truncate: %v", err)
	}
	if n != len(after) {
		t.Fatalf("consumed = %d, want %d", n, len(after))
	}
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	if records[1].Sequence != 2 {
		t.Fatalf("last record seq = %d, want 2", records[1].Sequence)
	}
}

// TestTruncateTailDropsTruncatedPayloadTail covers a torn tail where the header
// is complete but the declared payload runs past EOF.
func TestTruncateTailDropsTruncatedPayloadTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.log")
	a := mustMarshal(t, rec(1, "alpha"))
	// A whole magic + a header claiming a large payload that is not present.
	header := make([]byte, len(recordMagic)+4+4+8+8)
	copy(header, recordMagic)
	// payload length = 999, beyond what the file holds
	header[4] = 0xE7
	header[5] = 0x03
	header[6] = 0
	header[7] = 0
	writeJournal(t, path, a, header)

	want := len(a)
	if err := TruncateTail(context.Background(), path); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != want {
		t.Fatalf("after truncate len=%d, want %d", len(after), want)
	}
	records, n, err := UnmarshalAll(after)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if n != len(after) || len(records) != 1 {
		t.Fatalf("records=%d consumed=%d want 1 record fully consumed", len(records), n)
	}
}

// TestTruncateTailFailsOnMidSegmentCorruption enforces the hard constraint that
// a structurally whole but invalid record (bad checksum) in the middle must fail
// explicitly rather than be silently truncated away.
func TestTruncateTailFailsOnMidSegmentCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.log")
	a := mustMarshal(t, rec(1, "alpha"))
	// A complete, well-framed record whose checksum does not verify.
	bad := mustMarshal(t, rec(2, "beta"))
	bad[len(bad)-1] ^= 0xFF // flip a payload bit so the checksum no longer matches
	writeJournal(t, path, a, bad)

	err := TruncateTail(context.Background(), path)
	if err == nil {
		t.Fatal("truncate succeeded, want mid-segment corruption to fail explicitly")
	}

	// The corrupt file must be left untouched, not silently repaired.
	after, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if len(after) != len(a)+len(bad) {
		t.Fatalf("corrupt file was modified: len=%d, want %d", len(after), len(a)+len(bad))
	}
}

// TestTruncateTailEmptyFileAndNoRecords covers the degenerate inputs so they do
// not panic or spuriously truncate.
func TestTruncateTailEmptyFileAndNoRecords(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "journal.log")
		writeJournal(t, path)
		if err := TruncateTail(context.Background(), path); err != nil {
			t.Fatalf("truncate empty: %v", err)
		}
		fi, _ := os.Stat(path)
		if fi.Size() != 0 {
			t.Fatalf("empty file size = %d, want 0", fi.Size())
		}
	})

	t.Run("only_torn_tail", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "journal.log")
		writeJournal(t, path, []byte("garbage-no-records"))
		if err := TruncateTail(context.Background(), path); err != nil {
			t.Fatalf("truncate torn-only: %v", err)
		}
		fi, _ := os.Stat(path)
		if fi.Size() != 0 {
			t.Fatalf("torn-only size = %d, want 0", fi.Size())
		}
	})
}
