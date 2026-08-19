package recovery

import (
	"context"
	"errors"
	"fmt"
)

var ErrVersionMonotonicityViolated = errors.New("recovery: version monotonicity violated")
var ErrHashChainMismatch = errors.New("recovery: hash chain mismatch")

type Versioned interface {
	GetID() string
	GetVersion() int
}

func CheckVersionMonotonicity(items []Versioned) error {
	seen := make(map[string]int, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		id := item.GetID()
		version := item.GetVersion()
		if previous, ok := seen[id]; ok && version <= previous {
			return fmt.Errorf("%w: id=%s previous=%d current=%d", ErrVersionMonotonicityViolated, id, previous, version)
		}
		seen[id] = version
	}
	return nil
}

type HashChainItem interface {
	PreviousHash() string
	CurrentHash() string
}

func CheckHashChain(items []HashChainItem) error {
	for i := 1; i < len(items); i++ {
		if items[i].PreviousHash() != items[i-1].CurrentHash() {
			return ErrHashChainMismatch
		}
	}
	return nil
}

type IntegrityFunc func(ctx context.Context) error

type IntegrityChecker struct {
	checks []IntegrityFunc
}

func NewIntegrityChecker(checks ...IntegrityFunc) *IntegrityChecker {
	return &IntegrityChecker{checks: checks}
}

func (c *IntegrityChecker) Verify(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	for _, check := range c.checks {
		if check == nil {
			continue
		}
		if err := check(ctx); err != nil {
			return err
		}
	}
	return nil
}
