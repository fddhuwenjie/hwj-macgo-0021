package scheduler

import (
    "context"
    "errors"
    "os"
    "path/filepath"
    "testing"
    "time"
)

func TestAnnotationBug05(t *testing.T) {
    path := filepath.Join(t.TempDir(), "tasks.json")
    store := NewFileTaskStore(path)
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    task := Task{ID: "late", Status: TaskPending, CreatedAt: now, UpdatedAt: now, NextRun: now, MaxAttempts: 2}
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    var violations []string
    if err := store.Save(ctx, []Task{task}); !errors.Is(err, context.Canceled) {
        violations = append(violations, "cancelled direct save was accepted")
    }
    if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
        violations = append(violations, "cancelled direct save created a file")
    }
    _ = os.Remove(path)
    runner := NewRunner(store, func(call context.Context, _ Task) error { return call.Err() }, WithClock(func() time.Time { return now }))
    runner.tasks[task.ID] = &task
    runner.execute(ctx, task)
    if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
        violations = append(violations, "runner persisted after lifecycle cancellation")
    }
    if len(violations) != 0 { t.Fatalf("violations=%v", violations) }
}

func TestAnnotationControlAnnotationBug05(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
