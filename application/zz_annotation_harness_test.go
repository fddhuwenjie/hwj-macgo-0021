package application_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug22(t *testing.T) {
    ctx := context.Background()
    now := time.Date(2026, 2, 6, 10, 0, 0, 0, time.UTC)
    store := repository.NewMemoryStore()
    a, _ := repository.NewEntity("a", "item", map[string]string{"value":"old-a"}, now)
    b, _ := repository.NewEntity("b", "item", map[string]string{"value":"old-b"}, now)
    if err := store.Put(ctx, a, 0); err != nil { t.Fatal(err) }
    if err := store.Put(ctx, b, 0); err != nil { t.Fatal(err) }
    calls := 0
    run := func(call context.Context, _ application.TransactionFunc) error {
        calls++
        tx, err := store.WithTransaction(call); if err != nil { return err }
        nextA, _ := repository.NewEntity("a", "item", map[string]string{"value":"new-a"}, now); nextA.Version = 2
        nextB, _ := repository.NewEntity("b", "item", map[string]string{"value":"new-b"}, now); nextB.Version = 2
        if err := tx.Put(call, nextA, 1); err != nil { return err }
        if err := tx.Put(call, nextB, 1); err != nil { return err }
        concurrent, _ := repository.NewEntity("b", "item", map[string]string{"value":"concurrent"}, now); concurrent.Version = 2
        if err := store.Put(call, concurrent, 1); err != nil { return err }
        return tx.Commit(call)
    }
    runner := application.NewTransactionRunner(run, application.WithRetry(1, 0, func(error) bool { return false }))
    err := runner.Run(ctx, func(context.Context) error { return nil })
    if !errors.Is(err, repository.ErrConflict) || calls != 1 { t.Fatalf("commit error=%v calls=%d", err, calls) }
    gotA, err := store.Get(ctx, "a"); if err != nil { t.Fatal(err) }
    var value map[string]string; if err := gotA.Decode(&value); err != nil { t.Fatal(err) }
    if gotA.Version != 1 || value["value"] != "old-a" { t.Fatalf("partial commit version=%d value=%v", gotA.Version, value) }
}

func TestAnnotationControlAnnotationBug22(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
