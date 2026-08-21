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
	c.seq++
	sequence := c.seq
	previous := c.lastHash
	c.mu.Unlock()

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

	c.mu.Lock()
	c.events = append(c.events, e)
	c.lastHash = e.Hash
	c.mu.Unlock()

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
