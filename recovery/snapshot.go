package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Snapshot struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	Checksum  string    `json:"checksum"`
	File      string    `json:"file,omitempty"`
}

type State struct {
	Version int `json:"version"`
	Data    any `json:"data,omitempty"`
}

type SnapshotManager struct {
	dir  string
	keep int
	mu   sync.Mutex
	now  func() time.Time
}

func NewSnapshotManager(dir string, keep int) *SnapshotManager {
	if keep <= 0 {
		keep = 3
	}
	_ = os.MkdirAll(dir, 0o755)
	return &SnapshotManager{dir: dir, keep: keep, now: time.Now}
}

func (m *SnapshotManager) SetClock(now func() time.Time) {
	if now != nil {
		m.now = now
	}
}

func (m *SnapshotManager) TakeSnapshot(ctx context.Context, state State) (*Snapshot, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if state.Version < 0 {
		return nil, errors.New(`recovery: snapshot version must be >= 0`)
	}

	payload, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf(`recovery: marshal snapshot: %w`, err)
	}

	sum := sha256.Sum256(payload)
	checksum := hex.EncodeToString(sum[:])
	ts := m.now().UTC().Format(`20060102T150405.000000000Z07:00`)
	file := filepath.Join(m.dir, fmt.Sprintf("snapshot-%s-v%d.snap", ts, state.Version))
	tmp := file + ".tmp"

	if err := os.WriteFile(tmp, payload, 0o644); err != nil {
		return nil, fmt.Errorf(`recovery: write snapshot temp: %w`, err)
	}
	if err := os.Rename(tmp, file); err != nil {
		_ = os.Remove(tmp)
		return nil, fmt.Errorf(`recovery: commit snapshot: %w`, err)
	}

	snap := &Snapshot{
		Version:   state.Version,
		CreatedAt: m.now().UTC(),
		Checksum:  checksum,
		File:      file,
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.rotateLocked(ctx); err != nil {
		return snap, err
	}
	return snap, nil
}

func (m *SnapshotManager) ListSnapshots(ctx context.Context) ([]Snapshot, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, fmt.Errorf(`recovery: read snapshot dir: %w`, err)
	}

	snaps := make([]Snapshot, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "snapshot-") || !strings.HasSuffix(e.Name(), ".snap") {
			continue
		}
		path := filepath.Join(m.dir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var st State
		if err := json.Unmarshal(raw, &st); err != nil {
			continue
		}
		sum := sha256.Sum256(raw)
		snaps = append(snaps, Snapshot{
			Version:   st.Version,
			CreatedAt: snapshotTime(e.Name()),
			Checksum:  hex.EncodeToString(sum[:]),
			File:      path,
		})
	}

	sort.Slice(snaps, func(i, j int) bool {
		if snaps[i].Version == snaps[j].Version {
			return snaps[i].CreatedAt.Before(snaps[j].CreatedAt)
		}
		return snaps[i].Version < snaps[j].Version
	})
	return snaps, nil
}

func (m *SnapshotManager) rotateLocked(ctx context.Context) error {
	snaps, err := m.ListSnapshots(ctx)
	if err != nil {
		return err
	}
	if len(snaps) <= m.keep {
		return nil
	}
	for _, snap := range snaps[:len(snaps)-m.keep] {
		if snap.File != "" {
			_ = os.Remove(snap.File)
		}
	}
	return nil
}

func snapshotTime(name string) time.Time {
	s := strings.TrimSuffix(strings.TrimPrefix(name, "snapshot-"), ".snap")
	idx := strings.LastIndex(s, "-v")
	if idx > 0 {
		s = s[:idx]
	}
	if t, err := time.Parse(`20060102T150405.000000000Z07:00`, s); err == nil {
		return t
	}
	return time.Time{}
}
