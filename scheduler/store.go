package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Store interface {
	Load(ctx context.Context) ([]Task, error)
	Save(ctx context.Context, tasks []Task) error
}

type FileTaskStore struct {
	path string
	mu   sync.Mutex
}

func NewFileTaskStore(path string) *FileTaskStore {
	return &FileTaskStore{path: path}
}

func (s *FileTaskStore) Load(ctx context.Context) ([]Task, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf(`scheduler: load tasks: %w`, err)
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf(`scheduler: decode tasks: %w`, err)
	}
	return tasks, nil
}

func (s *FileTaskStore) Save(ctx context.Context, tasks []Task) error {
	if ctx == nil {
		ctx = context.Background()
	}
	// Honor the lifecycle boundary: a cancelled context means the caller has
	// aborted, so a late-arriving snapshot must not be committed to disk. This
	// mirrors Load, which already refuses on a cancelled context, and prevents
	// a shutdown-time failure image from becoming the "latest result" after
	// restart.
	select {
	case <-ctx.Done():
		return fmt.Errorf(`scheduler: save aborted: %w`, ctx.Err())
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf(`scheduler: create dir: %w`, err)
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf(`scheduler: encode tasks: %w`, err)
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf(`scheduler: write tasks temp: %w`, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf(`scheduler: commit tasks: %w`, err)
	}
	return nil
}
