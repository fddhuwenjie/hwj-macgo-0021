package application

import (
	"context"
	"errors"
	"time"
)

type TransactionFunc func(ctx context.Context) error

type TransactionRunner struct {
	run       func(ctx context.Context, fn TransactionFunc) error
	retry     bool
	maxRetry  int
	delay     time.Duration
	retryable func(error) bool
}

type RunnerOption func(*TransactionRunner)

func WithRetry(maxRetry int, delay time.Duration, retryable func(error) bool) RunnerOption {
	return func(r *TransactionRunner) {
		if maxRetry > 0 {
			r.retry = true
			r.maxRetry = maxRetry
		}
		if delay < 0 {
			delay = 0
		}
		r.delay = delay
		r.retryable = retryable
	}
}

func NewTransactionRunner(run func(ctx context.Context, fn TransactionFunc) error, opts ...RunnerOption) *TransactionRunner {
	r := &TransactionRunner{run: run}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	if r.retry && r.retryable == nil {
		r.retryable = func(error) bool { return true }
	}
	return r
}

func (r *TransactionRunner) Run(ctx context.Context, fn TransactionFunc) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if r == nil || r.run == nil {
		return errors.New("application: nil transaction runner")
	}
	for attempt := 0; ; attempt++ {
		err := r.run(ctx, fn)
		if err == nil {
			return nil
		}
		if !r.retry || attempt > r.maxRetry {
			return err
		}
		if r.retryable != nil && !r.retryable(err) {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(r.delay):
		}
	}
}
