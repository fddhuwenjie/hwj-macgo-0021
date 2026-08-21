package repository

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStoreGetDoesNotShareDataWithStorage(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	store := NewMemoryStore()

	original := &Entity{
		ID:        "ent-1",
		Type:      "proposal",
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
		Data:      []byte(`hello`),
	}
	if err := store.Put(context.Background(), original, 0); err != nil {
		t.Fatalf("put: %v", err)
	}

	got, err := store.Get(context.Background(), "ent-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	// Mutate the bytes returned to the caller. The stored entity must be
	// unaffected because the repository owns its own backing storage.
	got.Data[0] = 'J'

	again, err := store.Get(context.Background(), "ent-1")
	if err != nil {
		t.Fatalf("get again: %v", err)
	}
	if string(again.Data) != `hello` {
		t.Fatalf("stored data mutated via returned slice: got %q, want %q", again.Data, `hello`)
	}
	if again.Version != 1 {
		t.Fatalf("version advanced without a Put: got %d, want %d", again.Version, 1)
	}

	// Mutating the second returned slice must not affect the first either.
	again.Data[0] = 'X'
	if string(got.Data) != `Jello` {
		t.Fatalf("independent reads share storage: got %q", got.Data)
	}
}
