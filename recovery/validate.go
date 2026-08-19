package recovery

import (
	"errors"
	"fmt"
	"hash/crc32"
)

var ErrRecoveryValidation = errors.New(`recovery: validation failed`)

func Validate(records []Record) error {
	if len(records) == 0 {
		return nil
	}

	var lastSeq uint64
	var lastVersion int

	for i, r := range records {
		if i == 0 {
			lastSeq = r.Sequence
			lastVersion = r.Version
		} else {
			if r.Sequence != lastSeq+1 {
				return fmt.Errorf(`%w: sequence non-monotonic at %d`, ErrRecoveryValidation, i)
			}
			if r.Version < lastVersion {
				return fmt.Errorf(`%w: version regression at %d`, ErrRecoveryValidation, i)
			}
			lastSeq = r.Sequence
			lastVersion = r.Version
		}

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
