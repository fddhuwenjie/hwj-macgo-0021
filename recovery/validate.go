package recovery

import (
	"errors"
	"fmt"
	"hash/crc32"
)

var (
	ErrRecoveryValidation  = errors.New(`recovery: validation failed`)
	ErrSequenceNonContiguous = fmt.Errorf(`%w: non-contiguous sequence`, ErrRecoveryValidation)
)

// Validate verifies that an entire batch of records is internally consistent
// before any record is allowed to touch a projection store. It rejects gaps
// (sequence jumps), regressions, duplicates, checksum mismatches and bad
// metadata. Callers MUST run Validate to completion and only apply records
// when it returns nil; applying a partially-validated batch leaves the
// projection in a half-trusted, half-out-of-bounds state.
func Validate(records []Record) error {
	if len(records) == 0 {
		return nil
	}

	// Track the sequence we expect to see next. The first record seeds the
	// baseline; every subsequent record must be exactly prev+1. This catches
	// both forward gaps ("序号跳跃") and backwards regressions/duplicates in
	// a single comparison, since any value other than prev+1 is illegal.
	var lastSeq uint64
	var lastVersion int
	haveLast := false

	for i, r := range records {
		if haveLast {
			expected := lastSeq + 1
			if r.Sequence != expected {
				return fmt.Errorf(
					`%w at index %d: expected sequence %d, got %d`,
					ErrSequenceNonContiguous, i, expected, r.Sequence,
				)
			}
			if r.Version < lastVersion {
				return fmt.Errorf(`%w: version regression at %d`, ErrRecoveryValidation, i)
			}
		}
		lastSeq = r.Sequence
		lastVersion = r.Version
		haveLast = true

		if r.Version < 0 {
			return fmt.Errorf(`%w: negative version at %d`, ErrRecoveryValidation, i)
		}
		if r.Checksum != crc32.Checksum(r.Payload, crcTable) {
			return fmt.Errorf(`%w: checksum mismatch at %d`, ErrRecoveryValidation, i)
		}
		if r.CreatedAt.IsZero() {
			return fmt.Errorf(`%w: zero creation time at %d`, ErrRecoveryValidation, i)
		}
	}

	return nil
}
