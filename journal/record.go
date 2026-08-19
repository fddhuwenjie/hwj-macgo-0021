package journal

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

const (
	magic      = "JRNL"
	HeaderSize = 24
	maxPayload = 64 * 1024 * 1024
)

type Record struct {
	Version  uint32
	Seq      uint64
	Length   uint32
	Checksum uint32
	Payload  []byte
}

func NewRecord(version uint32, seq uint64, payload []byte) Record {
	payloadCopy := append([]byte(nil), payload...)
	return Record{
		Version: version,
		Seq:     seq,
		Length:  uint32(len(payloadCopy)),
		Payload: payloadCopy,
	}
}

func (r *Record) Encode() ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("journal: nil record")
	}
	if len(r.Payload) > maxPayload {
		return nil, ErrPayloadTooLarge
	}
	if uint32(len(r.Payload)) != r.Length {
		return nil, fmt.Errorf("journal: payload length %d does not match header length %d", len(r.Payload), r.Length)
	}

	hdr := make([]byte, 20)
	binary.BigEndian.PutUint32(hdr[0:4], r.Version)
	binary.BigEndian.PutUint64(hdr[4:12], r.Seq)
	binary.BigEndian.PutUint32(hdr[12:16], r.Length)
	r.Checksum = crc32.ChecksumIEEE(append(hdr, r.Payload...))

	var buf bytes.Buffer
	buf.WriteString(magic)
	buf.Write(hdr)
	_ = binary.Write(&buf, binary.BigEndian, r.Checksum)
	buf.Write(r.Payload)

	return buf.Bytes(), nil
}

func Decode(data []byte) (Record, int, error) {
	if len(data) < HeaderSize {
		return Record{}, 0, ErrShortHeader
	}
	if string(data[:4]) != magic {
		return Record{}, 0, ErrBadMagic
	}

	hdr := data[4:24]
	version := binary.BigEndian.Uint32(hdr[0:4])
	seq := binary.BigEndian.Uint64(hdr[4:12])
	length := binary.BigEndian.Uint32(hdr[12:16])
	checksum := binary.BigEndian.Uint32(hdr[16:20])

	if length > maxPayload {
		return Record{}, 0, ErrPayloadTooLarge
	}

	consume := HeaderSize + int(length)
	if len(data) < consume {
		return Record{}, 0, ErrTruncatedPayload
	}

	payload := data[HeaderSize:consume]
	sum := crc32.ChecksumIEEE(append(hdr, payload...))
	if sum != checksum {
		return Record{}, 0, ErrChecksumMismatch
	}

	return Record{
		Version:  version,
		Seq:      seq,
		Length:   length,
		Checksum: checksum,
		Payload:  append([]byte(nil), payload...),
	}, consume, nil
}

func (r Record) String() string {
	return fmt.Sprintf("journal.Record{Version:%d Seq:%d Length:%d Checksum:%08x}", r.Version, r.Seq, r.Length, r.Checksum)
}
