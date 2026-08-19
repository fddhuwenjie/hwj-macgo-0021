package clockidcodec

import (
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func EncodeID(prefix string, t time.Time, seq uint64) string {
	if prefix == "" {
		prefix = "id"
	}
	var buf [16]byte
	binary.BigEndian.PutUint64(buf[:8], uint64(t.UnixNano()))
	binary.BigEndian.PutUint64(buf[8:], seq)
	enc := encoding.EncodeToString(buf[:])
	return fmt.Sprintf("%s_%s", prefix, strings.ToLower(enc))
}

func DecodeID(s string) (string, time.Time, uint64, error) {
	idx := strings.LastIndex(s, "_")
	if idx <= 0 || idx == len(s)-1 {
		return "", time.Time{}, 0, fmt.Errorf("invalid id format")
	}
	prefix := s[:idx]
	enc := strings.ToUpper(s[idx+1:])
	raw, err := encoding.DecodeString(enc)
	if err != nil || len(raw) != 16 {
		return "", time.Time{}, 0, fmt.Errorf("invalid id payload: %w", err)
	}
	ts := binary.BigEndian.Uint64(raw[:8])
	seq := binary.BigEndian.Uint64(raw[8:])
	return prefix, time.Unix(0, int64(ts)).UTC(), seq, nil
}
