package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

type ProvenanceRecord struct {
	Step   string
	Source string
	Hash   string
	At     time.Time
}

type ProvenanceChain struct {
	mu      sync.Mutex
	records []ProvenanceRecord
}

func NewProvenanceChain() *ProvenanceChain {
	return &ProvenanceChain{}
}

func (c *ProvenanceChain) Append(step, source string) ProvenanceRecord {
	c.mu.Lock()
	defer c.mu.Unlock()

	previous := ""
	if len(c.records) > 0 {
		previous = c.records[len(c.records)-1].Hash
	}
	at := time.Now()
	record := ProvenanceRecord{
		Step:   step,
		Source: source,
		At:     at,
	}
	record.Hash = hashProvenance(previous, step, source, at)
	c.records = append(c.records, record)
	return record
}

func (c *ProvenanceChain) Verify() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	previous := ""
	for _, record := range c.records {
		expected := hashProvenance(previous, record.Step, record.Source, record.At)
		if record.Hash != expected {
			return errors.New("audit: provenance chain verification failed")
		}
		previous = record.Hash
	}
	return nil
}

func (c *ProvenanceChain) Records() []ProvenanceRecord {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := make([]ProvenanceRecord, len(c.records))
	copy(out, c.records)
	return out
}

func hashProvenance(previous, step, source string, at time.Time) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%d", previous, step, source, at.UnixNano())
	return hex.EncodeToString(h.Sum(nil))
}
