package journal

import (
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

type Reader struct {
	r io.Reader
}

func NewReader(r io.Reader) *Reader {
	return &Reader{r: r}
}

func (r *Reader) Read(ctx context.Context) (Record, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}

	header := make([]byte, HeaderSize)
	if _, err := io.ReadFull(r.r, header); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return Record{}, io.EOF
		}
		return Record{}, err
	}

	if string(header[:4]) != magic {
		return Record{}, ErrBadMagic
	}

	version := binary.BigEndian.Uint32(header[4:8])
	seq := binary.BigEndian.Uint64(header[8:16])
	length := binary.BigEndian.Uint32(header[16:20])
	checksum := binary.BigEndian.Uint32(header[20:24])

	if length > maxPayload {
		return Record{}, ErrPayloadTooLarge
	}

	payload := make([]byte, int(length))
	if _, err := io.ReadFull(r.r, payload); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return Record{}, ErrTruncatedPayload
		}
		return Record{}, err
	}

	sum := crc32.ChecksumIEEE(append(header[4:24], payload...))
	if sum != checksum {
		return Record{}, ErrChecksumMismatch
	}

	return Record{
		Version:  version,
		Seq:      seq,
		Length:   length,
		Checksum: checksum,
		Payload:  payload,
	}, nil
}

func (r *Reader) All(ctx context.Context) ([]Record, error) {
	var out []Record
	for {
		rec, err := r.Read(ctx)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out = append(out, rec)
	}
}

func TruncateToLastValid(data []byte) (int, error) {
	offset := 0
	last := 0

	for offset < len(data) {
		if len(data)-offset < HeaderSize {
			return last, nil
		}

		rec, n, err := Decode(data[offset:])
		if err != nil {
			if errors.Is(err, ErrShortHeader) || errors.Is(err, ErrTruncatedPayload) {
				return last, nil
			}
			return last, err
		}

		_ = rec
		offset += n
		last = offset
	}

	return last, nil
}
