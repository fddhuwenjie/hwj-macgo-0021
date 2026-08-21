package journal_test

import (
    "context"
    "errors"
    "os"
    "path/filepath"
    "testing"
    "time"
    "hwj-macgo-0021/journal"
    "hwj-macgo-0021/recovery"
)

type annotationFailWriter struct{}
func (annotationFailWriter) Write(p []byte) (int, error) { if len(p) == 0 { return 0, errors.New("write failed") }; return 1, errors.New("write failed") }

func TestAnnotationBug16(t *testing.T) {
    writer := journal.NewWriter(annotationFailWriter{}, 1, 7)
    if _, err := writer.Append(context.Background(), []byte("payload")); err == nil { t.Fatal("write failure hidden") }
    if writer.NextSeq() != 7 { t.Fatalf("next sequence=%d", writer.NextSeq()) }
    record := recovery.Record{Sequence:1, Version:1, CreatedAt:time.Date(2026,1,1,0,0,0,0,time.UTC), Payload:[]byte("ok")}
    encoded, err := recovery.MarshalRecord(record); if err != nil { t.Fatal(err) }
    path := filepath.Join(t.TempDir(), "journal.bin")
    if err := os.WriteFile(path, encoded, 0o644); err != nil { t.Fatal(err) }
    if err := recovery.TruncateTail(context.Background(), path); err != nil { t.Fatal(err) }
    repaired, _ := os.ReadFile(path); _, valid, err := recovery.UnmarshalAll(repaired)
    if err != nil || valid != len(repaired) { t.Fatalf("valid=%d len=%d err=%v", valid, len(repaired), err) }
}

func TestAnnotationControlAnnotationBug16(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
