package repository

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// TestEvidenceRepositoryIndexesProposalAndRoundIndependently reproduces the
// reported defect: the same proposal opens two approval rounds, evidence is
// attached to each round, and the repository must keep proposal-keyed and
// round-keyed indexes independent.
//
// Before the fix, SaveEvidence read ProposalID twice (instead of RoundID for
// the round index) and appended into byProposal under the round branch. That
// collapsed every round's evidence onto the proposal id, so FindByRound for
// round one returned an empty slice even though evidence had been saved, and
// FindByRound for round two never carried its own evidence.
func TestEvidenceRepositoryIndexesProposalAndRoundIndependently(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	repo := NewLocalEvidenceRepository()
	ctx := context.Background()

	// Same proposal, two rounds. Each round gets its own evidence node.
	roundOneEvidence, err := domain.NewEvidenceNode(
		"e-r1-1", "proposal-1", "round-1", "snapshot", "", 1,
		map[string]string{"round": "1"}, now,
	)
	if err != nil {
		t.Fatalf("new round1 evidence: %v", err)
	}
	roundTwoEvidence, err := domain.NewEvidenceNode(
		"e-r2-1", "proposal-1", "round-2", "snapshot", "", 1,
		map[string]string{"round": "2"}, now.Add(time.Hour),
	)
	if err != nil {
		t.Fatalf("new round2 evidence: %v", err)
	}

	if err := repo.SaveEvidence(ctx, roundOneEvidence); err != nil {
		t.Fatalf("save round1 evidence: %v", err)
	}
	if err := repo.SaveEvidence(ctx, roundTwoEvidence); err != nil {
		t.Fatalf("save round2 evidence: %v", err)
	}

	// Proposal index must surface both rounds' evidence.
	byProposal, err := repo.FindByProposal(ctx, "proposal-1")
	if err != nil {
		t.Fatalf("FindByProposal: %v", err)
	}
	if len(byProposal) != 2 {
		t.Fatalf("FindByProposal proposal-1 = %d items, want 2", len(byProposal))
	}

	// Round index must be scoped per round. Round one must NOT be empty.
	roundOne, err := repo.FindByRound(ctx, "round-1")
	if err != nil {
		t.Fatalf("FindByRound round-1: %v", err)
	}
	if len(roundOne) != 1 {
		t.Fatalf("FindByRound round-1 = %d items, want 1 (was empty before fix)", len(roundOne))
	}
	if roundOne[0].ID != "e-r1-1" {
		t.Fatalf("round-1 evidence id = %q, want e-r1-1", roundOne[0].ID)
	}
	if roundOne[0].RoundID != "round-1" {
		t.Fatalf("round-1 evidence RoundID = %q, want round-1", roundOne[0].RoundID)
	}

	// Round two must carry only its own evidence, never round one's.
	roundTwo, err := repo.FindByRound(ctx, "round-2")
	if err != nil {
		t.Fatalf("FindByRound round-2: %v", err)
	}
	if len(roundTwo) != 1 {
		t.Fatalf("FindByRound round-2 = %d items, want 1", len(roundTwo))
	}
	if roundTwo[0].ID != "e-r2-1" {
		t.Fatalf("round-2 evidence id = %q, want e-r2-1", roundTwo[0].ID)
	}

	// A foreign round must not surface another proposal's evidence.
	if other, err := repo.FindByRound(ctx, "round-other"); err != nil || len(other) != 0 {
		t.Fatalf("FindByRound round-other = %v (err %v), want empty", other, err)
	}
}

// TestEvidenceRepositoryFindByRoundEmptyForProposalKeyedID guards against the
// regression where the round index was keyed by ProposalID: a caller asking
// for evidence by the proposal id through the round API must get nothing,
// because the proposal id is not a round id.
func TestEvidenceRepositoryFindByRoundEmptyForProposalKeyedID(t *testing.T) {
	now := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)
	repo := NewLocalEvidenceRepository()
	ctx := context.Background()

	ev, err := domain.NewEvidenceNode(
		"e-1", "proposal-1", "round-1", "snapshot", "", 1, nil, now,
	)
	if err != nil {
		t.Fatalf("new evidence: %v", err)
	}
	if err := repo.SaveEvidence(ctx, ev); err != nil {
		t.Fatalf("save evidence: %v", err)
	}

	if got, err := repo.FindByRound(ctx, "proposal-1"); err != nil || len(got) != 0 {
		t.Fatalf("FindByRound(proposal-1) = %v (err %v), want empty (proposal id is not a round id)", got, err)
	}
}
