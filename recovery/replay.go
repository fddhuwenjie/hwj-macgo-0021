package recovery

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"time"
)

const recordMagic = "RCRD"

var crcTable = crc32.MakeTable(crc32.IEEE)

type Record struct {
	Sequence  uint64
	Version   int
	CreatedAt time.Time
	Payload   []byte
	Checksum  uint32
}

type JournalReader interface {
	ReadAll(ctx context.Context) ([]Record, error)
}

// RecoveryStore receives validated, contiguous records during replay.
type RecoveryStore interface {
	ApplyRecord(ctx context.Context, r Record) error
}

// Replay reads an entire journal batch, validates it as a whole, and only then
// applies records to the projection store. The full batch is verified before
// any write so a non-contiguous or otherwise malformed batch is rejected
// atomically rather than leaving the projection in a half-applied,
// half-out-of-bounds state.
func Replay(ctx context.Context, reader JournalReader, store RecoveryStore) error {
	if reader == nil {
		return errors.New(`recovery: nil journal reader`)
	}
	if store == nil {
		return errors.New(`recovery: nil recovery store`)
	}

	records, err := reader.ReadAll(ctx)
	if err != nil {
		return fmt.Errorf(`recovery: read journal: %w`, err)
	}

	// Validate the whole batch up front. No record is applied until this
	// returns nil, so a sequence gap (or any other integrity fault) cannot
	// leak partial, out-of-bounds state into the projection.
	if err := Validate(records); err != nil {
		return fmt.Errorf(`recovery: validate batch: %w`, err)
	}

	for _, r := range records {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := store.ApplyRecord(ctx, r); err != nil {
			return fmt.Errorf(`recovery: apply record seq=%d: %w`, r.Sequence, err)
		}
	}
	return nil
}

func MarshalRecord(r Record) ([]byte, error) {
	if r.Version < 0 {
		return nil, errors.New(`recovery: record version must be >= 0`)
	}
	if len(r.Payload) > int(^uint32(0)>>1) {
		return nil, errors.New(`recovery: payload too large`)
	}

	var buf bytes.Buffer
	buf.WriteString(recordMagic)

	if err := binary.Write(&buf, binary.LittleEndian, uint32(len(r.Payload))); err != nil {
		return nil, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, uint32(r.Version)); err != nil {
		return nil, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, r.Sequence); err != nil {
		return nil, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, r.CreatedAt.UTC().UnixNano()); err != nil {
		return nil, err
	}

	buf.Write(r.Payload)
	sum := crc32.Checksum(r.Payload, crcTable)
	r.Checksum = sum
	if err := binary.Write(&buf, binary.LittleEndian, sum); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func UnmarshalAll(data []byte) ([]Record, int, error) {
	var records []Record
	offset := 0

	for offset < len(data) {
		start := offset

		if len(data)-offset < len(recordMagic) {
			return records, start, fmt.Errorf(`recovery: incomplete magic at offset %d`, offset)
		}
		if string(data[offset:offset+len(recordMagic)]) != recordMagic {
			return records, start, fmt.Errorf(`recovery: bad magic at offset %d`, offset)
		}
		offset += len(recordMagic)

		if len(data)-offset < 4+4+8+8+4 {
			return records, start, fmt.Errorf(`recovery: incomplete header at offset %d`, start)
		}

		payloadLen := int(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
		version := int(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
		sequence := binary.LittleEndian.Uint64(data[offset : offset+8])
		offset += 8
		createdNano := int64(binary.LittleEndian.Uint64(data[offset : offset+8]))
		offset += 8

		if len(data)-offset < payloadLen+4 {
			return records, start, fmt.Errorf(`recovery: incomplete payload at offset %d`, start)
		}

		payload := data[offset : offset+payloadLen]
		offset += payloadLen
		checksum := binary.LittleEndian.Uint32(data[offset : offset+4])
		offset += 4

		if checksum != crc32.Checksum(payload, crcTable) {
			return records, start, fmt.Errorf(`recovery: checksum mismatch at offset %d`, start)
		}

		records = append(records, Record{
			Sequence:  sequence,
			Version:   version,
			CreatedAt: time.Unix(0, createdNano).UTC(),
			Payload:   payload,
			Checksum:  checksum,
		})
	}

	return records, offset, nil
}
