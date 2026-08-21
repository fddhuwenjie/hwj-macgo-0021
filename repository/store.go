package repository

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrNotFound      = errors.New(`repository: not found`)
	ErrConflict      = errors.New(`repository: conflict`)
	ErrInvalidEntity = errors.New(`repository: invalid entity`)
	ErrClosed        = errors.New(`repository: closed`)
)

type Entity struct {
	ID        string
	Type      string
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
	Data      []byte
}

func NewEntity(id, typ string, value any, now time.Time) (*Entity, error) {
	if id == `` || typ == `` || now.IsZero() {
		return nil, ErrInvalidEntity
	}
	ent := &Entity{ID: id, Type: typ, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := ent.Encode(value); err != nil {
		return nil, err
	}
	return ent, nil
}

func (e *Entity) Clone() *Entity {
	if e == nil {
		return nil
	}
	return &Entity{ID: e.ID, Type: e.Type, Version: e.Version, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt, Data: append([]byte(nil), e.Data...)}
}

func (e *Entity) Encode(value any) error {
	if e == nil || value == nil {
		return ErrInvalidEntity
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	e.Data = append([]byte(nil), b...)
	return nil
}

func (e *Entity) Decode(value any) error {
	if e == nil || value == nil {
		return ErrInvalidEntity
	}
	return json.Unmarshal(e.Data, value)
}

func (e *Entity) Valid() error {
	if e == nil || e.ID == `` || e.Type == `` || e.Version < 1 || len(e.Data) == 0 {
		return ErrInvalidEntity
	}
	if e.CreatedAt.IsZero() || e.UpdatedAt.IsZero() || e.UpdatedAt.Before(e.CreatedAt) {
		return ErrInvalidEntity
	}
	return nil
}

type Store interface {
	Get(ctx context.Context, id string) (*Entity, error)
	Put(ctx context.Context, ent *Entity, expectedVersion int64) error
	Delete(ctx context.Context, id string, expectedVersion int64) error
	List(ctx context.Context, typ string) ([]*Entity, error)
	WithTransaction(ctx context.Context) (Transaction, error)
	Close(ctx context.Context) error
}

type Transaction interface {
	Get(ctx context.Context, id string) (*Entity, error)
	Put(ctx context.Context, ent *Entity, expectedVersion int64) error
	Delete(ctx context.Context, id string, expectedVersion int64) error
	List(ctx context.Context, typ string) ([]*Entity, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type MemoryStore struct {
	mu       sync.RWMutex
	entities map[string]*Entity
	closed   bool
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entities: map[string]*Entity{}}
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func cloneEntityMap(in map[string]*Entity) map[string]*Entity {
	out := make(map[string]*Entity, len(in))
	for k, v := range in {
		out[k] = v.Clone()
	}
	return out
}

func (s *MemoryStore) Get(ctx context.Context, id string) (*Entity, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	if id == `` {
		return nil, ErrInvalidEntity
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrClosed
	}
	ent, ok := s.entities[id]
	if !ok {
		return nil, ErrNotFound
	}
	return ent.Clone(), nil
}

func (s *MemoryStore) Put(ctx context.Context, ent *Entity, expectedVersion int64) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	if ent == nil || expectedVersion < 0 {
		return ErrInvalidEntity
	}
	if err := ent.Valid(); err != nil {
		return err
	}
	if expectedVersion == 0 && ent.Version != 1 {
		return ErrInvalidEntity
	}
	if expectedVersion > 0 && ent.Version != expectedVersion+1 {
		return ErrInvalidEntity
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	old, exists := s.entities[ent.ID]
	if expectedVersion == 0 {
		if exists {
			return ErrConflict
		}
	} else {
		if !exists {
			return ErrNotFound
		}
		if old.Version != expectedVersion {
			return ErrConflict
		}
	}
	s.entities[ent.ID] = ent.Clone()
	return nil
}

func (s *MemoryStore) Delete(ctx context.Context, id string, expectedVersion int64) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	if id == `` || expectedVersion < 0 {
		return ErrInvalidEntity
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	old, ok := s.entities[id]
	if !ok {
		return ErrNotFound
	}
	if expectedVersion > 0 && old.Version != expectedVersion {
		return ErrConflict
	}
	delete(s.entities, id)
	return nil
}

func (s *MemoryStore) List(ctx context.Context, typ string) ([]*Entity, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrClosed
	}
	out := make([]*Entity, 0)
	for _, ent := range s.entities {
		if typ == `` || ent.Type == typ {
			out = append(out, ent.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *MemoryStore) WithTransaction(ctx context.Context) (Transaction, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrClosed
	}
	return &tx{store: s, changes: map[string]*Entity{}, deletes: map[string]struct{}{}, expected: map[string]int64{}, deleteExpected: map[string]int64{}}, nil
}

func (s *MemoryStore) Close(ctx context.Context) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

type tx struct {
	store          *MemoryStore
	mu             sync.Mutex
	changes        map[string]*Entity
	deletes        map[string]struct{}
	expected       map[string]int64
	deleteExpected map[string]int64
	closed         bool
}

func (t *tx) Get(ctx context.Context, id string) (*Entity, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, ErrClosed
	}
	if _, ok := t.deletes[id]; ok {
		return nil, ErrNotFound
	}
	if ent, ok := t.changes[id]; ok {
		return ent.Clone(), nil
	}
	return t.store.Get(ctx, id)
}

func (t *tx) List(ctx context.Context, typ string) ([]*Entity, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, ErrClosed
	}
	base, err := t.store.List(ctx, typ)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*Entity, len(base))
	for _, ent := range base {
		byID[ent.ID] = ent.Clone()
	}
	for id, ent := range t.changes {
		if typ == `` || ent.Type == typ {
			byID[id] = ent.Clone()
		}
	}
	for id := range t.deletes {
		if _, ok := byID[id]; ok {
			delete(byID, id)
		}
	}
	out := make([]*Entity, 0, len(byID))
	for _, ent := range byID {
		out = append(out, ent)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (t *tx) Put(ctx context.Context, ent *Entity, expectedVersion int64) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return ErrClosed
	}
	if ent == nil || expectedVersion < 0 {
		return ErrInvalidEntity
	}
	if err := ent.Valid(); err != nil {
		return err
	}
	if expectedVersion == 0 && ent.Version != 1 {
		return ErrInvalidEntity
	}
	if expectedVersion > 0 && ent.Version != expectedVersion+1 {
		return ErrInvalidEntity
	}
	if _, ok := t.deletes[ent.ID]; ok {
		return ErrConflict
	}
	if changed, ok := t.changes[ent.ID]; ok {
		if expectedVersion == 0 {
			return ErrConflict
		}
		if changed.Version != expectedVersion {
			return ErrConflict
		}
		t.changes[ent.ID] = ent.Clone()
		t.expected[ent.ID] = expectedVersion
		return nil
	}
	base, err := t.store.Get(ctx, ent.ID)
	if err != nil {
		if err == ErrNotFound {
			if expectedVersion != 0 {
				return ErrNotFound
			}
		} else {
			return err
		}
	} else {
		if expectedVersion == 0 {
			return ErrConflict
		}
		if base.Version != expectedVersion {
			return ErrConflict
		}
	}
	t.changes[ent.ID] = ent.Clone()
	t.expected[ent.ID] = expectedVersion
	return nil
}

func (t *tx) Delete(ctx context.Context, id string, expectedVersion int64) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return ErrClosed
	}
	if id == `` || expectedVersion < 0 {
		return ErrInvalidEntity
	}
	if ent, ok := t.changes[id]; ok {
		if expectedVersion > 0 && ent.Version != expectedVersion {
			return ErrConflict
		}
		delete(t.changes, id)
		t.deletes[id] = struct{}{}
		t.deleteExpected[id] = expectedVersion
		return nil
	}
	if _, ok := t.deletes[id]; ok {
		return ErrNotFound
	}
	base, err := t.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if expectedVersion > 0 && base.Version != expectedVersion {
		return ErrConflict
	}
	t.deletes[id] = struct{}{}
	t.deleteExpected[id] = expectedVersion
	return nil
}

func (t *tx) Commit(ctx context.Context) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}
	t.closed = true
	changes := cloneEntityMap(t.changes)
	expected := make(map[string]int64, len(t.expected))
	for k, v := range t.expected {
		expected[k] = v
	}
	deletes := make(map[string]struct{}, len(t.deletes))
	for k := range t.deletes {
		deletes[k] = struct{}{}
	}
	deleteExpected := make(map[string]int64, len(t.deleteExpected))
	for k, v := range t.deleteExpected {
		deleteExpected[k] = v
	}
	t.mu.Unlock()
	changeIDs := make([]string, 0, len(changes))
	for id := range changes {
		changeIDs = append(changeIDs, id)
	}
	deleteIDs := make([]string, 0, len(deletes))
	for id := range deletes {
		deleteIDs = append(deleteIDs, id)
	}
	sort.Strings(changeIDs)
	sort.Strings(deleteIDs)
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	if t.store.closed {
		return ErrClosed
	}
	next := cloneEntityMap(t.store.entities)
	for _, id := range deleteIDs {
		if _, ok := changes[id]; ok {
			continue
		}
		old, ok := next[id]
		if !ok {
			return ErrNotFound
		}
		if exp, ok := deleteExpected[id]; ok && exp > 0 && old.Version != exp {
			return ErrConflict
		}
		delete(next, id)
	}
	for _, id := range changeIDs {
		ent := changes[id]
		exp := expected[id]
		if exp == 0 {
			if _, ok := next[id]; ok {
				return ErrConflict
			}
		} else {
			old, ok := next[id]
			if !ok {
				return ErrNotFound
			}
			// Optimistic locking requires an exact version match. A stale
			// transaction captured expectedVersion from a snapshot that a
			// concurrently committed transaction has already superseded, so
			// the committed version is now strictly greater than expected.
			// The previous `currentVersion < exp` check let such a stale
			// commit overwrite the newer result; reject any mismatch to
			// preserve snapshot identity and refuse stale commits.
			if old.Version != exp {
				return ErrConflict
			}
		}
		next[id] = ent.Clone()
	}
	t.store.entities = next
	return nil
}

func (t *tx) Rollback(ctx context.Context) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.changes = map[string]*Entity{}
	t.deletes = map[string]struct{}{}
	t.expected = map[string]int64{}
	t.deleteExpected = map[string]int64{}
	t.closed = true
	return nil
}
