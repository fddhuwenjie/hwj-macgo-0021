package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrHashBroken   = errors.New("audit: hash broken")
	ErrChainBroken  = errors.New("audit: chain broken")
	ErrTailMismatch = errors.New("audit: tail mismatch")
)

type Event struct {
	Sequence   uint64            `json:"sequence"`
	Timestamp  time.Time         `json:"timestamp"`
	Actor      string            `json:"actor"`
	Action     string            `json:"action"`
	EntityType string            `json:"entity_type"`
	EntityID   string            `json:"entity_id"`
	Details    map[string]string `json:"details,omitempty"`
	PrevHash   string            `json:"prev_hash"`
	Hash       string            `json:"hash"`
}

func CloneDetails(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}

	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}

	return out
}

func (e Event) ComputeHash() string {
	payload := struct {
		Sequence          uint64            `json:"sequence"`
		TimestampUnixNano int64             `json:"timestamp_unix_nano"`
		Actor             string            `json:"actor"`
		Action            string            `json:"action"`
		EntityType        string            `json:"entity_type"`
		EntityID          string            `json:"entity_id"`
		Details           map[string]string `json:"details,omitempty"`
		PrevHash          string            `json:"prev_hash"`
	}{
		Sequence:          e.Sequence,
		TimestampUnixNano: e.Timestamp.UnixNano(),
		Actor:             e.Actor,
		Action:            e.Action,
		EntityType:        e.EntityType,
		EntityID:          e.EntityID,
		Details:           CloneDetails(e.Details),
		PrevHash:          e.PrevHash,
	}

	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (e Event) WithHash() Event {
	e.Hash = e.ComputeHash()
	return e
}
