package recovery

import (
    "context"
    "hash/crc32"
    "testing"
    "time"
)

type annotationReader struct{ records []Record }
func (r annotationReader) ReadAll(context.Context) ([]Record, error) { return r.records, nil }
type annotationStore struct{ applied []uint64 }
func (s *annotationStore) ApplyRecord(_ context.Context, r Record) error { s.applied = append(s.applied, r.Sequence); return nil }

func TestAnnotationBug06(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    makeRecord := func(seq uint64) Record {
        payload := []byte{byte(seq)}
        return Record{Sequence: seq, Version: 1, CreatedAt: now, Payload: payload, Checksum: crc32.Checksum(payload, crcTable)}
    }
    records := []Record{makeRecord(1), makeRecord(3)}
    if err := Validate(records); err == nil { t.Fatal("sequence gap accepted") }
    store := &annotationStore{}
    if err := Replay(context.Background(), annotationReader{records}, store); err == nil { t.Fatal("invalid journal replayed") }
    if len(store.applied) != 0 { t.Fatalf("partial projection=%v", store.applied) }
}

func TestAnnotationControlAnnotationBug06(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
