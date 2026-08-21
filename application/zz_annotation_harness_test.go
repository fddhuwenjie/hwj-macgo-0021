package application_test

import (
    "context"
    "fmt"
    "sync"
    "sync/atomic"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/audit"
)

type annotationConcurrentAggregate struct{ id, state string; version int }
func (a *annotationConcurrentAggregate) ID() string { return a.id }
func (a *annotationConcurrentAggregate) State() string { return a.state }
func (a *annotationConcurrentAggregate) Version() int { return a.version }
func (a *annotationConcurrentAggregate) Transition(_ context.Context, target string) error { a.state = target; a.version++; return nil }
type annotationConcurrentStore struct{ items map[string]application.EngineAggregate; mu sync.Mutex; saves int }
func (s *annotationConcurrentStore) WithinTransaction(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (s *annotationConcurrentStore) Load(_ context.Context, id string) (application.EngineAggregate, error) { return s.items[id], nil }
func (s *annotationConcurrentStore) Save(_ context.Context, _ application.EngineAggregate) error { s.mu.Lock(); s.saves++; s.mu.Unlock(); return nil }

func TestAnnotationBug28(t *testing.T) {
    const workers = 16
    chain := audit.NewChain()
    store := &annotationConcurrentStore{items:map[string]application.EngineAggregate{}}
    for index := 0; index < workers; index++ { id := fmt.Sprintf("proposal-%02d", index); store.items[id] = &annotationConcurrentAggregate{id:id, state:"draft", version:1} }
    var arrived atomic.Int32
    release := make(chan struct{})
    engine := application.NewEngine(store, func(ctx context.Context, _ string, args ...any) {
        arrived.Add(1); <-release
        details := make(map[string]string, 2048)
        for index := 0; index < 2048; index++ { details[fmt.Sprintf("key-%04d", index)] = fmt.Sprint(args...) }
        if _, err := chain.Append(ctx, "worker", "submit", "proposal", fmt.Sprint(args...), details); err != nil { return }
    })
    var wg sync.WaitGroup
    for id := range store.items { id := id; wg.Add(1); go func(){ defer wg.Done(); _ = engine.Submit(context.Background(), id) }() }
    deadline := time.Now().Add(3*time.Second)
    for arrived.Load() != workers && time.Now().Before(deadline) { time.Sleep(time.Millisecond) }
    if arrived.Load() != workers { t.Fatalf("arrived=%d", arrived.Load()) }
    close(release); wg.Wait()
    for len(chain.Events()) != workers && time.Now().Before(deadline) { time.Sleep(time.Millisecond) }
    if len(chain.Events()) != workers { t.Fatalf("events=%d", len(chain.Events())) }
    if err := chain.Verify(); err != nil { t.Fatalf("audit chain=%v", err) }
}

func TestAnnotationControlAnnotationBug28(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
