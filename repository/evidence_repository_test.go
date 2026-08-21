package repository

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestLocalEvidenceRepositoryDoesNotAliasPayload reproduces the cross-object
// memory aliasing bug: a caller that edits the details returned from a query
// must not write through to the stored evidence node. Otherwise the next read
// surfaces the rewritten payload and the evidence hash is invalidated.
func TestLocalEvidenceRepositoryDoesNotAliasPayload(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	const id, proposal, round = "e-1", "proposal-1", "round-1"
	node, err := domain.NewEvidenceNode(id, proposal, round, "snapshot", "", 1,
		map[string]string{"ok": "true", "stage": "frozen"}, now)
	if err != nil {
		t.Fatalf("new evidence: %v", err)
	}
	storedHash := node.Hash

	repo := NewLocalEvidenceRepository()
	if err := repo.SaveEvidence(context.Background(), node); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Boundary 1: the repository return must own its own payload map. Mutating
	// the returned nodes must not reach back into the store.
	first, err := repo.FindByRound(context.Background(), round)
	if err != nil || len(first) != 1 {
		t.Fatalf("FindByRound = %v err=%v", first, err)
	}
	if first[0].Payload["ok"] != "true" {
		t.Fatalf("payload before mutation = %#v", first[0].Payload)
	}
	first[0].Payload["ok"] = "tampered"
	first[0].Payload["injected"] = "yes"

	second, err := repo.FindByRound(context.Background(), round)
	if err != nil {
		t.Fatalf("FindByRound(second) = %v", err)
	}
	if second[0].Payload["ok"] != "true" {
		t.Fatalf("repository aliased payload: second read = %#v", second[0].Payload)
	}
	if _, ok := second[0].Payload["injected"]; ok {
		t.Fatalf("repository aliased payload: injected key survived = %#v", second[0].Payload)
	}
	if second[0].Hash != storedHash || !second[0].Verify() {
		t.Fatalf("evidence hash invalidated: stored=%s got=%s verify=%v",
			storedHash, second[0].Hash, second[0].Verify())
	}

	// FindByProposal shares the same collect path and must isolate too.
	byProposal, err := repo.FindByProposal(context.Background(), proposal)
	if err != nil {
		t.Fatalf("FindByProposal = %v", err)
	}
	byProposal[0].Payload["ok"] = "tampered"
	third, err := repo.FindByRound(context.Background(), round)
	if err != nil {
		t.Fatalf("FindByRound(third) = %v", err)
	}
	if third[0].Payload["ok"] != "true" || third[0].Hash != storedHash {
		t.Fatalf("FindByProposal aliased payload: third read = %#v", third[0].Payload)
	}
}
