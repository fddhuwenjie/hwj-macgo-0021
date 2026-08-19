package clockidcodec

import (
	"sync"
	"time"
)

type IDGenerator interface {
	NewID(prefix string) string
}

type ClockIDGenerator struct {
	clock   Clock
	mu      sync.Mutex
	counter uint64
}

func NewIDGenerator(c Clock) *ClockIDGenerator {
	if c == nil {
		c = NewSystemClock()
	}
	return &ClockIDGenerator{clock: c}
}

func (g *ClockIDGenerator) NewID(prefix string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.counter++
	return EncodeID(prefix, g.clock.Now(), g.counter)
}

func NewID(prefix string, t time.Time, seq uint64) string {
	return EncodeID(prefix, t, seq)
}
