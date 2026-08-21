package scheduler

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

type Runner struct {
	store   Store
	handler TaskHandler
	backoff BackoffFunc
	now     func() time.Time
	timeout time.Duration

	mu       sync.Mutex
	tasks    map[TaskID]*Task
	stopOnce sync.Once
	stop     chan struct{}
	wg       sync.WaitGroup
}

type Option func(*Runner)

func WithClock(now func() time.Time) Option {
	return func(r *Runner) { r.now = now }
}

func WithBackoff(b BackoffFunc) Option {
	return func(r *Runner) {
		if b != nil {
			r.backoff = b
		}
	}
}

func WithTimeout(d time.Duration) Option {
	return func(r *Runner) {
		if d > 0 {
			r.timeout = d
		}
	}
}

func NewRunner(store Store, handler TaskHandler, opts ...Option) *Runner {
	r := &Runner{
		store:   store,
		handler: handler,
		backoff: ExponentialBackoff(time.Second, time.Minute),
		now:     time.Now,
		timeout: 30 * time.Second,
		tasks:   make(map[TaskID]*Task),
		stop:    make(chan struct{}),
	}
	for _, o := range opts {
		o(r)
	}
	return r
}

func (r *Runner) Start(ctx context.Context) error {
	if err := r.Reload(ctx); err != nil {
		return err
	}
	r.wg.Add(1)
	go r.loop(ctx)
	return nil
}

func (r *Runner) Stop(ctx context.Context) error {
	r.stopOnce.Do(func() {
		close(r.stop)
	})

	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

func (r *Runner) Reload(ctx context.Context) error {
	tasks, err := r.store.Load(ctx)
	if err != nil {
		return err
	}

	r.mu.Lock()
	r.tasks = make(map[TaskID]*Task, len(tasks))
	for i := range tasks {
		t := tasks[i]
		if t.Status == TaskRunning {
			t.Status = TaskPending
		}
		if t.Status == TaskPending || t.Status == TaskFailed {
			if t.MaxAttempts > 0 && t.Attempts >= t.MaxAttempts {
				continue
			}
		}
		r.tasks[t.ID] = &t
	}
	r.mu.Unlock()
	return nil
}

func (r *Runner) Submit(ctx context.Context, t Task) error {
	if t.ID == "" {
		return errors.New(`scheduler: task id must not be empty`)
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = r.now()
	}
	if t.UpdatedAt.IsZero() {
		t.UpdatedAt = t.CreatedAt
	}
	if t.NextRun.IsZero() {
		t.NextRun = r.now()
	}
	if t.Generation <= 0 {
		t.Generation = 1
	}
	if t.MaxAttempts <= 0 {
		t.MaxAttempts = 1
	}
	if t.Status == "" {
		t.Status = TaskPending
	}

	r.mu.Lock()
	r.tasks[t.ID] = &t
	tasks := r.snapshotLocked()
	r.mu.Unlock()

	return r.store.Save(ctx, tasks)
}

func (r *Runner) loop(ctx context.Context) {
	defer r.wg.Done()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stop:
			return
		case <-ticker.C:
			r.runDue(ctx)
		}
	}
}

func (r *Runner) runDue(ctx context.Context) {
	now := r.now()
	var due []Task

	r.mu.Lock()
	for _, t := range r.tasks {
		if t.IsDue(now) {
			t.MarkStart(now)
			due = append(due, *t)
		}
	}
	r.mu.Unlock()

	for _, t := range due {
		t := t
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			r.execute(ctx, t)
		}()
	}
}

func (r *Runner) execute(parent context.Context, t Task) {
	ctx, cancel := context.WithTimeout(parent, r.timeout)
	defer cancel()

	err := r.handler(ctx, t)
	now := r.now()

	// Lifecycle boundary: if the runner's parent context was cancelled while
	// the handler ran, neither apply the resulting state transition nor
	// persist a late image. A per-task timeout cancels only the derived ctx,
	// leaving parent.Err() nil, so retry state below is still recorded and
	// saved. A shutdown cancels parent, in which case the on-disk image is
	// left untouched and must not be overwritten by the failure snapshot — it
	// must not survive restart as the "latest result".
	if parent.Err() != nil {
		return
	}

	r.mu.Lock()
	current, ok := r.tasks[t.ID]
	if !ok {
		r.mu.Unlock()
		return
	}

	if err != nil {
		next := now.Add(r.backoff(current.Attempts))
		current.MarkFailure(now, err, next)
	} else {
		current.MarkSuccess(now)
	}

	tasks := r.snapshotLocked()
	r.mu.Unlock()

	// Persist under the lifecycle (parent) context, never under
	// context.Background(). Save honors the boundary as a backstop: if parent
	// is cancelled between the check above and the write, Save refuses rather
	// than committing a late failure image.
	_ = r.store.Save(parent, tasks)
}

func (r *Runner) snapshotLocked() []Task {
	tasks := make([]Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		tasks = append(tasks, *t)
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})
	return tasks
}
