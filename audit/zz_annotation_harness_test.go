package audit_test

import (
    "context"
    "hash/crc32"
    "testing"
    "time"
    "hwj-macgo-0021/audit"
    "hwj-macgo-0021/recovery"
)

func TestAnnotationBug27(t *testing.T) {
    chain := audit.NewChain()
    chain.Reset("checkpoint-tail", 41)
    event, err := chain.Append(context.Background(), "actor", "restore", "round", "r1", nil)
    if err != nil { t.Fatal(err) }
    if event.Sequence != 42 || event.PrevHash != "checkpoint-tail" { t.Fatalf("event=%+v", event) }
    now := time.Date(2026, 2, 11, 10, 0, 0, 0, time.UTC)
    makeRecord := func(sequence uint64, version int) recovery.Record {
        payload := []byte{byte(sequence), byte(version)}
        return recovery.Record{Sequence:sequence, Version:version, CreatedAt:now.Add(time.Duration(sequence)*time.Second), Payload:payload, Checksum:crc32.ChecksumIEEE(payload)}
    }
    records := []recovery.Record{makeRecord(1, 1), makeRecord(2, 3), makeRecord(3, 2)}
    if err := recovery.Validate(records); err == nil { t.Fatal("version regression accepted") }
}

func TestAnnotationControlAnnotationBug27(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
