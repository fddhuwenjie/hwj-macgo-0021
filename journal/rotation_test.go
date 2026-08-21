package journal

import "testing"

// TestRotatorRotatesWhenLimitReached locks in the contract that the write which
// brings a segment to its limit rotates immediately and returns the new segment
// number. Previously Record used a strict ">" comparison, so a segment with a
// MaxEntries limit of N did not rotate until entry N+1, leaving one extra
// record in the segment and never reporting the rotation to the caller.
func TestRotatorRotatesWhenLimitReached(t *testing.T) {
	r := NewRotator(RotationPolicy{MaxEntries: 2, MaxBytes: 1 << 30})

	// First entry: 1 of 2, no rotation, still on the initial segment.
	rotated, seg := r.Record(10)
	if rotated {
		t.Fatal("first record should not rotate")
	}
	if seg != "000000" {
		t.Fatalf("segment after first record = %q, want 000000", seg)
	}

	// Second entry: reaches the limit, must rotate immediately and report the
	// new segment number to the caller.
	rotated, seg = r.Record(10)
	if !rotated {
		t.Fatal("second record should rotate as soon as the limit is reached")
	}
	if seg != "000001" {
		t.Fatalf("segment after second record = %q, want 000001 (new segment)", seg)
	}
	if r.CurrentSegment() != "000001" {
		t.Fatalf("current segment = %q, want 000001", r.CurrentSegment())
	}

	// Counters reset on the new segment.
	if cur, entries, bytes := r.Snapshot(); cur != "000001" || entries != 0 || bytes != 0 {
		t.Fatalf("after rotation snapshot = (%q, %d entries, %d bytes), want (000001, 0, 0)", cur, entries, bytes)
	}
}

// TestRotatorRotatesOnByteLimit mirrors the entry limit for the byte budget.
func TestRotatorRotatesOnByteLimit(t *testing.T) {
	r := NewRotator(RotationPolicy{MaxEntries: 1 << 30, MaxBytes: 16})

	rotated, seg := r.Record(16)
	if !rotated {
		t.Fatal("record reaching byte limit should rotate")
	}
	if seg != "000001" {
		t.Fatalf("segment after byte-limit record = %q, want 000001", seg)
	}
}

func TestNextSegmentIncrements(t *testing.T) {
	cases := map[string]string{
		"000000": "000001",
		"000009": "00000a",
		"00000z": "000010",
		"zzzzzz": "zzzzzz0",
	}
	for in, want := range cases {
		if got := nextSegment(in); got != want {
			t.Errorf("nextSegment(%q) = %q, want %q", in, got, want)
		}
	}
}
