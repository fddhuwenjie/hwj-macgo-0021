package journal

import (
	"sync"
)

type RotationPolicy struct {
	MaxEntries int
	MaxBytes   int64
}

type Rotator struct {
	mu             sync.Mutex
	policy         RotationPolicy
	currentSegment string
	currentEntries int
	currentBytes   int64
}

func NewRotator(policy RotationPolicy) *Rotator {
	if policy.MaxEntries <= 0 {
		policy.MaxEntries = 1024
	}
	if policy.MaxBytes <= 0 {
		policy.MaxBytes = 64 * 1024
	}
	return &Rotator{
		policy:         policy,
		currentSegment: "000000",
	}
}

func (r *Rotator) CurrentSegment() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.currentSegment
}

// Record accounts for a newly written entry of the given size and decides
// whether the active segment should rotate. It returns whether rotation
// occurred and the segment that is now active: the new segment immediately
// after a rotation, otherwise the still-current segment.
func (r *Rotator) Record(size int64) (bool, string) {
	if size < 0 {
		size = 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.currentEntries++
	r.currentBytes += size

	// Rotate as soon as a limit is reached (>=), not one entry past it (>): the
	// write that brings the segment to its limit must switch to the next segment
	// immediately and report the new segment number to the caller.
	if r.currentEntries >= r.policy.MaxEntries || r.currentBytes >= r.policy.MaxBytes {
		rotated := r.rotateLocked()
		return true, rotated
	}
	return false, r.currentSegment
}

func (r *Rotator) Rotate() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rotateLocked()
}

func (r *Rotator) rotateLocked() string {
	r.currentSegment = nextSegment(r.currentSegment)
	r.currentEntries = 0
	r.currentBytes = 0
	return r.currentSegment
}

func (r *Rotator) Snapshot() (segment string, entries int, bytes int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.currentSegment, r.currentEntries, r.currentBytes
}

func nextSegment(current string) string {
	b := []byte(current)
	for i := len(b) - 1; i >= 0; i-- {
		switch {
		case b[i] >= '0' && b[i] < '9':
			b[i]++
			return string(b)
		case b[i] == '9':
			b[i] = 'a'
			return string(b)
		case b[i] >= 'a' && b[i] < 'z':
			b[i]++
			return string(b)
		case b[i] == 'z':
			b[i] = '0'
		}
	}
	return current + "0"
}
