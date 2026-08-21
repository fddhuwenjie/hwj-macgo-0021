package recovery

import (
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
)

// recordHeaderSize is the fixed prefix of a recovery record: magic plus
// payload-length, version, sequence and created-at fields.
const recordHeaderSize = len(recordMagic) + 4 + 4 + 8 + 8

// tailKind classifies the bytes that follow the last fully-valid record.
type tailKind int

const (
	tailNone tailKind = iota // no trailing bytes: the journal is complete
	tailCorrupt              // trailing bytes form a torn/partial record: safe to truncate
	tailMidSegment           // a structurally whole record is present but invalid: must fail
)

// classifyTail inspects the trailing bytes (data[valid:]) to decide whether they
// constitute a truncatable torn tail or a structurally whole but invalid record
// (mid-segment corruption) that must surface as an explicit failure.
//
// A torn tail is always a *prefix* of a would-be record, so it never contains a
// complete frame (magic + header + full payload + checksum). A complete frame
// whose magic or checksum is wrong is mid-segment corruption, not a torn write.
func classifyTail(trailing []byte) tailKind {
	if len(trailing) == 0 {
		return tailNone
	}

	// An incomplete header, or a header whose declared payload runs past the end
	// of the file, means the tail was torn by a partial write: truncate it.
	if len(trailing) < recordHeaderSize {
		return tailCorrupt
	}

	payloadLen := int(binary.LittleEndian.Uint32(trailing[len(recordMagic):]))
	if payloadLen < 0 || len(trailing) < recordHeaderSize+payloadLen+4 {
		return tailCorrupt
	}

	// A whole record frame is present. If its framing or checksum is wrong that
	// is mid-segment corruption and must fail rather than be silently dropped.
	if string(trailing[:len(recordMagic)]) != recordMagic {
		return tailMidSegment
	}
	payload := trailing[recordHeaderSize : recordHeaderSize+payloadLen]
	stored := binary.LittleEndian.Uint32(trailing[recordHeaderSize+payloadLen:])
	if stored != crc32.Checksum(payload, crcTable) {
		return tailMidSegment
	}

	// A trailing record that decodes cleanly but was not consumed by UnmarshalAll
	// should not happen; treat it defensively as mid-segment to avoid silent loss.
	return tailMidSegment
}

// TruncateTail repairs a journal file whose last record was torn by a failed
// write. It truncates the trailing partial bytes back to the last fully-valid
// record boundary. A complete journal is left untouched, and mid-segment
// corruption (a structurally whole but invalid record) fails explicitly rather
// than being silently discarded.
func TruncateTail(ctx context.Context, path string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf(`recovery: read journal: %w`, err)
	}

	_, valid, err := UnmarshalAll(data)
	if err != nil {
		// UnmarshalAll reports an error whenever bytes remain past the last valid
		// record. Decide whether those bytes are a truncatable torn tail or a
		// mid-segment corruption that must surface as an explicit failure.
		switch classifyTail(data[valid:]) {
		case tailCorrupt:
			// Fall through to truncate the torn tail at the valid boundary.
		case tailMidSegment:
			return fmt.Errorf(`recovery: mid-segment corruption at offset %d: %w`, valid, err)
		case tailNone:
			// An error with no trailing bytes is unexpected; surface it.
			return fmt.Errorf(`recovery: scan journal: %w`, err)
		}
	}

	// A complete, fully-valid journal must be preserved byte-for-byte.
	if valid == len(data) {
		return nil
	}

	// Torn tail: drop the trailing partial bytes back to the last valid boundary.
	if err := os.Truncate(path, int64(valid)); err != nil {
		return fmt.Errorf(`recovery: truncate journal: %w`, err)
	}
	return nil
}
