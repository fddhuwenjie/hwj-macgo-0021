package application_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/scheduler"
)

func TestAnnotationBug29(t *testing.T) {
    delay := scheduler.ExponentialBackoff(2*time.Millisecond, 4*time.Millisecond)(4)
    if delay != 4*time.Millisecond { t.Fatalf("backoff=%v", delay) }
    ctx, cancel := context.WithCancel(context.Background()); cancel()
    business := errors.New("retryable business failure")
    calls := 0
    runner := application.NewTransactionRunner(func(context.Context, application.TransactionFunc) error { calls++; return business }, application.WithRetry(3, delay, func(error) bool { return true }))
    err := runner.Run(ctx, func(context.Context) error { return nil })
    if !errors.Is(err, context.Canceled) || calls != 1 { t.Fatalf("err=%v calls=%d", err, calls) }
}

func TestAnnotationControlAnnotationBug29(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
