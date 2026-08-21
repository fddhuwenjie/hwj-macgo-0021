package audit

import (
	"context"
	"sync"
	"time"
)

type Chain struct {
	mu       sync.Mutex
	events   []Event
	lastHash string
	seq      uint64
}

func NewChain() *Chain {
	return &Chain{}
}

func (c *Chain) Append(ctx context.Context, actor, action, entityType, entityID string, details map[string]string) (Event, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Event{}, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Advance the sequence number, previous hash, appended event and tail
	// pointer in a single critical section.
	//
	// Splitting this into a read phase (seq++ / read lastHash) and a separate
	// write phase (append / update lastHash) let two concurrent appenders both
	// observe the same PrevHash during the gap and then fork the chain: a later
	// event's PrevHash no longer equals the previous event's Hash, so Verify()
	// reports ErrChainBroken, and the tail pointer lags so events appear briefly
	// missing. Holding the lock across the whole advance keeps the transition
	// atomic — PrevHash, the new event and lastHash move together.
	c.seq++
	sequence := c.seq
	previous := c.lastHash

	e := Event{
		Sequence:   sequence,
		Timestamp:  time.Now().UTC(),
		Actor:      actor,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    CloneDetails(details),
		PrevHash:   previous,
	}
	e.Hash = e.ComputeHash()

	c.events = append(c.events, e)
	c.lastHash = e.Hash

	return e, nil
}

func (c *Chain) Events() []Event {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := make([]Event, len(c.events))
	copy(out, c.events)
	return out
}

func (c *Chain) LastHash() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastHash
}

func (c *Chain) Reset(lastHash string, startSeq uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.events = nil
	c.lastHash = lastHash
	c.seq = startSeq
}

func (c *Chain) Verify() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	prev := ""
	for i, e := range c.events {
		if i > 0 && e.Sequence <= c.events[i-1].Sequence {
			return ErrChainBroken
		}
		if e.PrevHash != prev {
			return ErrChainBroken
		}
		if e.Hash != e.ComputeHash() {
			return ErrHashBroken
		}
		prev = e.Hash
	}

	if c.lastHash != prev {
		return ErrTailMismatch
	}

	return nil
}
