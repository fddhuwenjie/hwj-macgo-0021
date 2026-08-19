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

type RecoveryStore interface {
	ApplyRecord(ctx context.Context, r Record) error
}

func Replay(ctx context.Context, reader JournalReader, store RecoveryStore) error {
	records, err := reader.ReadAll(ctx)
	if err != nil {
		return fmt.Errorf(`recovery: read journal: %w`, err)
	}
	if err := Validate(records); err != nil {
		return fmt.Errorf(`recovery: validate journal: %w`, err)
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
