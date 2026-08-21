package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// newTestRunner wires a runner against a real FileTaskStore in a temp dir.
// The per-task timeout is long by default so a test that cancels the lifecycle
// is not racing a self-imposed deadline; tests that want a per-task timeout
// override it with WithTimeout.
func newTestRunner(t *testing.T, handler TaskHandler, opts ...Option) (*Runner, *FileTaskStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := NewFileTaskStore(path)
	opts = append([]Option{WithTimeout(2 * time.Second)}, opts...)
	r := NewRunner(store, handler, opts...)
	return r, store, path
}

func loadTasksFile(t *testing.T, path string) []Task {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read tasks: %v", err)
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}
	return tasks
}

func taskStatusOnDisk(t *testing.T, path, id string) (TaskStatus, bool) {
	t.Helper()
	for _, tt := range loadTasksFile(t, path) {
		if tt.ID == TaskID(id) {
			return tt.Status, true
		}
	}
	return "", false
}

// TestFileTaskStoreSaveRefusesCancelledContext pins the storage-side boundary:
// once the caller's context is cancelled, Save must not commit a snapshot to
// disk. This is what stops a late, post-cancel persistence from winning.
func TestFileTaskStoreSaveRefusesCancelledContext(t *testing.T) {
	store := NewFileTaskStore(filepath.Join(t.TempDir(), "tasks.json"))

	// Bootstrap the file with a known-good image so we can detect an overwrite.
	seed := []Task{{ID: "seed", Status: TaskPending, MaxAttempts: 1}}
	if err := store.Save(context.Background(), seed); err != nil {
		t.Fatalf("seed save: %v", err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	// Even though the payload changed, Save must refuse because the lifecycle
	// context is done — no late write may land.
	err := store.Save(cancelled, []Task{{ID: "late", Status: TaskFailed}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("save on cancelled ctx: err = %v, want context.Canceled", err)
	}

	got := loadTasksFile(t, store.path)
	if len(got) != 1 || got[0].ID != "seed" {
		t.Fatalf("file overwritten by cancelled save: %#v", got)
	}
}

// TestExecuteCancelledParentDoesNotPersistFailure reproduces the reported bug:
// when the runner's lifecycle (parent) context is cancelled while a task is
// running, the failure snapshot must not be written to disk, so a restart
// cannot resurrect the cancelled-while-running task as a "latest result".
//
// It drives execute() directly and joins the goroutine, so the assertion runs
// only after execute has reached (or skipped) its persistence step — there is
// no early-exit on a save count that Submit already satisfied.
func TestExecuteCancelledParentDoesNotPersistFailure(t *testing.T) {
	blockCh := make(chan struct{})
	var handlerErr error

	handler := func(ctx context.Context, task Task) error {
		<-blockCh            // hold the task in-flight until the test releases it
		handlerErr = ctx.Err() // context.Canceled once parent is cancelled
		return handlerErr
	}

	r, _, path := newTestRunner(t, handler)

	// Seed a pending task both in memory and on disk via Submit, using a live
	// context so the seed lands durably.
	seed := Task{ID: "task-1", MaxAttempts: 1}
	if err := r.Submit(context.Background(), seed); err != nil {
		t.Fatalf("submit: %v", err)
	}

	life, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Run execute() in a goroutine we can join on, so the disk assertion below
	// happens strictly after execute's persistence attempt.
	done := make(chan struct{})
	go func() {
		r.execute(life, seed)
		close(done)
	}()

	// Cancel the lifecycle while the task is still in-flight, then release the
	// handler so it returns ctx.Err().
	cancel()
	close(blockCh)
	<-done

	if !errors.Is(handlerErr, context.Canceled) {
		t.Fatalf("handler err = %v, want context.Canceled", handlerErr)
	}

	// The on-disk image must still hold only the pending seed — the late
	// failure write must have been blocked at the lifecycle boundary.
	got := loadTasksFile(t, path)
	if len(got) != 1 || got[0].ID != "task-1" || got[0].Status != TaskPending {
		t.Fatalf("disk image = %#v, want a single pending task-1 (no late failure write)", got)
	}
}

// TestExecutePerTaskTimeoutStillPersistsRetry confirms the boundary does not
// over-correct: a per-task timeout cancels only the derived execution context,
// not the parent lifecycle, so retry state must still be durably persisted.
func TestExecutePerTaskTimeoutStillPersistsRetry(t *testing.T) {
	handler := func(ctx context.Context, task Task) error {
		<-ctx.Done() // let the per-task timeout fire
		return ctx.Err()
	}

	r, _, path := newTestRunner(t, handler, WithTimeout(20*time.Millisecond))

	seed := Task{ID: "task-timeout", MaxAttempts: 3}
	if err := r.Submit(context.Background(), seed); err != nil {
		t.Fatalf("submit: %v", err)
	}

	life, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Drive execute directly; the per-task timeout fires well within the test
	// budget while the parent lifecycle stays alive.
	r.execute(life, seed)

	// The parent lifecycle is still alive, so the timeout failure must have
	// been persisted as a retryable Failed status.
	status, ok := taskStatusOnDisk(t, path, "task-timeout")
	if !ok || status != TaskFailed {
		t.Fatalf("disk status = %v ok=%v, want Failed (retry state persisted)", status, ok)
	}
}

// TestExecuteSuccessStillPersistsWhenParentAlive guards the happy path so the
// boundary guard cannot swallow a successful completion.
func TestExecuteSuccessStillPersistsWhenParentAlive(t *testing.T) {
	handler := func(ctx context.Context, task Task) error { return nil }

	r, _, path := newTestRunner(t, handler)

	seed := Task{ID: "task-ok", MaxAttempts: 1}
	if err := r.Submit(context.Background(), seed); err != nil {
		t.Fatalf("submit: %v", err)
	}

	life, cancel := context.WithCancel(context.Background())
	defer cancel()

	r.execute(life, seed)

	status, ok := taskStatusOnDisk(t, path, "task-ok")
	if !ok || status != TaskSucceeded {
		t.Fatalf("disk status = %v ok=%v, want Succeeded", status, ok)
	}
}
