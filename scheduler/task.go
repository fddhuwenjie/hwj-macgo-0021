package scheduler

import (
	"context"
	"errors"
	"time"
)

type TaskID string

type TaskStatus string

const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskSucceeded TaskStatus = "succeeded"
	TaskFailed    TaskStatus = "failed"
	TaskCancelled TaskStatus = "cancelled"
)

var ErrTaskCancelled = errors.New(`scheduler: task cancelled`)

type Task struct {
	ID          TaskID     `json:"id"`
	Generation  int        `json:"generation"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	NextRun     time.Time  `json:"next_run"`
	Status      TaskStatus `json:"status"`
	LastError   string     `json:"last_error,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Payload     []byte     `json:"payload,omitempty"`
}

type TaskResult struct {
	TaskID  TaskID
	Status  TaskStatus
	Attempt int
	Error   error
}

type TaskHandler func(ctx context.Context, task Task) error

func (t Task) IsDue(now time.Time) bool {
	if t.Status != TaskPending && t.Status != TaskFailed {
		return false
	}
	if t.MaxAttempts > 0 && t.Attempts >= t.MaxAttempts {
		return false
	}
	return !t.NextRun.After(now)
}

func (t *Task) MarkStart(now time.Time) {
	t.Status = TaskRunning
	t.Attempts++
	t.UpdatedAt = now
}

func (t *Task) MarkSuccess(now time.Time) {
	t.Status = TaskSucceeded
	t.LastError = ""
	t.UpdatedAt = now
}

func (t *Task) MarkFailure(now time.Time, err error, next time.Time) {
	t.Status = TaskFailed
	t.LastError = err.Error()
	t.NextRun = next
	t.UpdatedAt = now
}

func (t *Task) MarkCancelled(now time.Time) {
	t.Status = TaskCancelled
	t.UpdatedAt = now
}
