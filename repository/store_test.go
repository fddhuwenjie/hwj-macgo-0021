package repository

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestEntity(t *testing.T, id, typ string, version int64, now time.Time) *Entity {
	t.Helper()
	ent := &Entity{
		ID:        id,
		Type:      typ,
		Version:   version,
		CreatedAt: now,
		UpdatedAt: now,
		Data:      []byte(`{"v":"` + itoa(version) + `"}`),
	}
	if err := ent.Valid(); err != nil {
		t.Fatalf("invalid entity: %v", err)
	}
	return ent
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

// TestTransactionCommitRejectsStaleUpdateOverNewerConcurrentCommit is the
// regression test for the stale-commit-overwrites-latest bug. A transaction
// that captured expectedVersion from a snapshot must be rejected if another
// transaction committed a newer version of the same entity in the meantime.
//
// Sequence:
//
//	entity at version 1
//	TxA begins, stages update expected=1 -> version 2 (but does not commit)
//	TxB stages update expected=1 -> version 2 and commits first
//	TxA commits: must be rejected with ErrConflict (snapshot identity preserved)
func TestTransactionCommitRejectsStaleUpdateOverNewerConcurrentCommit(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)

	// Seed entity at version 1.
	if err := store.Put(ctx, newTestEntity(t, "e1", "proposal", 1, now), 0); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// TxA: read v1, stage an update expected=1 -> version 2 with content "A".
	txA, err := store.WithTransaction(ctx)
	if err != nil {
		t.Fatalf("txA begin: %v", err)
	}
	if _, err := txA.Get(ctx, "e1"); err != nil {
		t.Fatalf("txA get: %v", err)
	}
	entA := newTestEntity(t, "e1", "proposal", 2, now)
	entA.Data = []byte(`{"v":"A"}`)
	if err := txA.Put(ctx, entA, 1); err != nil {
		t.Fatalf("txA put: %v", err)
	}

	// TxB: read v1, stage an update expected=1 -> version 2 with content "B",
	// and commit it first.
	txB, err := store.WithTransaction(ctx)
	if err != nil {
		t.Fatalf("txB begin: %v", err)
	}
	entB := newTestEntity(t, "e1", "proposal", 2, now)
	entB.Data = []byte(`{"v":"B"}`)
	if err := txB.Put(ctx, entB, 1); err != nil {
		t.Fatalf("txB put: %v", err)
	}
	if err := txB.Commit(ctx); err != nil {
		t.Fatalf("txB commit: %v", err)
	}

	// TxA now commits against a stale expectedVersion. It MUST be rejected.
	err = txA.Commit(ctx)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("stale txA commit: want ErrConflict, got %v", err)
	}

	// The latest committed result must be B, not the stale A.
	got, err := store.Get(ctx, "e1")
	if err != nil {
		t.Fatalf("get after conflict: %v", err)
	}
	if string(got.Data) != `{"v":"B"}` {
		t.Fatalf("latest result = %s, want %q (stale commit overwrote newer data)", got.Data, `{"v":"B"}`)
	}
	if got.Version != 2 {
		t.Fatalf("version = %d, want 2", got.Version)
	}
}

// TestTransactionCommitAcceptsExactVersionMatch confirms the fix did not
// over-tighten: a transaction whose expectedVersion still matches the
// committed version must succeed.
func TestTransactionCommitAcceptsExactVersionMatch(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)

	if err := store.Put(ctx, newTestEntity(t, "e1", "proposal", 1, now), 0); err != nil {
		t.Fatalf("seed: %v", err)
	}

	tx, err := store.WithTransaction(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	ent := newTestEntity(t, "e1", "proposal", 2, now)
	ent.Data = []byte(`{"v":"ok"}`)
	if err := tx.Put(ctx, ent, 1); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: want nil, got %v", err)
	}
}

// TestTransactionCommitRejectsStaleUpdateWhenAnotherTxAdvancedTheVersion
// covers the commit-time check from a different angle: TxA stages an update
// expected=1 -> v2 while the store is at v1, TxB then advances the store to
// v2 (via its own expected=1 -> v2 update), and only then does TxA commit.
// The stale TxA must be rejected at commit time even though its Put staged
// successfully against the original v1.
func TestTransactionCommitRejectsStaleUpdateWhenAnotherTxAdvancedTheVersion(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)

	if err := store.Put(ctx, newTestEntity(t, "e1", "proposal", 1, now), 0); err != nil {
		t.Fatalf("seed v1: %v", err)
	}

	// TxA stages an update against the live v1 (expected=1 -> v2, content "A").
	txA, err := store.WithTransaction(ctx)
	if err != nil {
		t.Fatalf("txA begin: %v", err)
	}
	entA := newTestEntity(t, "e1", "proposal", 2, now)
	entA.Data = []byte(`{"v":"A"}`)
	if err := txA.Put(ctx, entA, 1); err != nil {
		t.Fatalf("txA put: %v", err)
	}

	// TxB stages the same expected=1 -> v2 transition and commits it first.
	txB, err := store.WithTransaction(ctx)
	if err != nil {
		t.Fatalf("txB begin: %v", err)
	}
	entB := newTestEntity(t, "e1", "proposal", 2, now)
	entB.Data = []byte(`{"v":"B"}`)
	if err := txB.Put(ctx, entB, 1); err != nil {
		t.Fatalf("txB put: %v", err)
	}
	if err := txB.Commit(ctx); err != nil {
		t.Fatalf("txB commit: %v", err)
	}

	// The store has advanced to v2. TxA's staged expectedVersion=1 is now stale.
	if err := txA.Commit(ctx); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale txA commit: want ErrConflict, got %v", err)
	}

	got, err := store.Get(ctx, "e1")
	if err != nil {
		t.Fatalf("get after conflict: %v", err)
	}
	if got.Version != 2 {
		t.Fatalf("version = %d, want 2", got.Version)
	}
	if string(got.Data) != `{"v":"B"}` {
		t.Fatalf("latest result = %s, want B (stale commit overwrote newer data)", got.Data)
	}
}
