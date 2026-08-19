package journal

import "errors"

var (
	ErrBadMagic         = errors.New("journal: bad magic")
	ErrShortHeader      = errors.New("journal: short header")
	ErrTruncatedPayload = errors.New("journal: truncated payload")
	ErrChecksumMismatch = errors.New("journal: checksum mismatch")
	ErrPayloadTooLarge  = errors.New("journal: payload too large")
)
