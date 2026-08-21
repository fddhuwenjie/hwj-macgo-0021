package application

import (
	"context"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

type decisionBatchRepo struct {
	round   *domain.Round
	saved   []*domain.Decision
	byKey   map[string]*domain.Decision
	findErr error
	saveErr error
}

func (r *decisionBatchRepo) FindRound(context.Context, string) (*domain.Round, error) {
	return r.round, r.findErr
}

func (r *decisionBatchRepo) FindDecisionByIdempotencyKey(_ context.Context, _, key string) (*domain.Decision, error) {
	if r.byKey == nil {
		return nil, nil
	}
	return r.byKey[key], nil
}

func (r *decisionBatchRepo) SaveDecision(_ context.Context, decision *domain.Decision) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saved = append(r.saved, decision.DeepCopy())
	if r.byKey == nil {
		r.byKey = map[string]*domain.Decision{}
	}
	r.byKey[decision.IdempotencyKey] = decision.DeepCopy()
	return nil
}

func TestDecisionBatchRecordBuildsDomainDecision(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	repo := &decisionBatchRepo{round: round}
	coordinator := NewDecisionBatchCoordinator(repo)
	coordinator.now = func() time.Time { return now }
	result, err := coordinator.Record(context.Background(), "round-1", []DecisionBatchItemInput{{
		ParticipantID: "p1", Status: domain.DecisionApprove, IdempotencyKey: "idem-1",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.HasFailures || len(result.Items) != 1 || !result.Items[0].Success {
		t.Fatalf("result = %#v", result)
	}
	if len(repo.saved) != 1 || repo.saved[0].Verdict != domain.DecisionApprove || repo.saved[0].RoundID != "round-1" {
		t.Fatalf("saved = %#v", repo.saved)
	}
}

func TestDecisionBatchRecordAcceptsStringVerdictAndReportsInvalidInput(t *testing.T) {
	now := time.Now().UTC()
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	repo := &decisionBatchRepo{round: round}
	coordinator := NewDecisionBatchCoordinator(repo)
	coordinator.now = func() time.Time { return now }
	result, err := coordinator.Record(context.Background(), "round-1", []DecisionBatchItemInput{
		{ParticipantID: "p1", Status: "approve", IdempotencyKey: "idem-1"},
		{ParticipantID: "p1", Status: "not-a-verdict", IdempotencyKey: "idem-2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || !result.Items[0].Success || result.Items[1].Success || !result.HasFailures {
		t.Fatalf("result = %#v", result)
	}
	if result.Items[1].Error == "" {
		t.Fatal("invalid verdict should have a stable error")
	}
}

// roundScopedDecisionRepo mirrors a real repository that scopes idempotency by
// round id, not by participant id. It records how many SaveDecision calls and
// FindDecisionByIdempotencyKey calls happened so the retry test can assert the
// coordinator kept state unchanged.
type roundScopedDecisionRepo struct {
	round    *domain.Round
	saved    []*domain.Decision
	byScope  map[string]*domain.Decision // key: roundID + "\x00" + idempotencyKey
	findErr  error
	saveErr  error
	findHits int
	saveHits int
}

func (r *roundScopedDecisionRepo) FindRound(context.Context, string) (*domain.Round, error) {
	return r.round, r.findErr
}

func (r *roundScopedDecisionRepo) FindDecisionByIdempotencyKey(_ context.Context, roundID, key string) (*domain.Decision, error) {
	r.findHits++
	if r.byScope == nil {
		return nil, nil
	}
	if d, ok := r.byScope[roundID+"\x00"+key]; ok {
		return d.DeepCopy(), nil
	}
	return nil, nil
}

func (r *roundScopedDecisionRepo) SaveDecision(_ context.Context, decision *domain.Decision) error {
	r.saveHits++
	if r.saveErr != nil {
		return r.saveErr
	}
	cp := decision.DeepCopy()
	r.saved = append(r.saved, cp)
	if r.byScope == nil {
		r.byScope = map[string]*domain.Decision{}
	}
	r.byScope[cp.RoundID+"\x00"+cp.IdempotencyKey] = cp.DeepCopy()
	return nil
}

// TestDecisionBatchRecordRetryKeepsStateUnchanged is the end-to-end regression
// for the duplicate-retry bug from the field report: a participant retries the
// same approval decision with the same idempotency key. The result must report
// success, return the original decision id, save no second decision and leave
// the round version untouched.
//
// Before the fix the coordinator passed item.ParticipantID where the round id
// belonged, so the scoped lookup never matched the prior decision; the retry
// fell through to SaveDecision, appended a second decision and bumped the round
// version a second time.
func TestDecisionBatchRecordRetryKeepsStateUnchanged(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 1, JoinedAt: now}}, now)
	if err != nil {
		t.Fatal(err)
	}
	repo := &roundScopedDecisionRepo{round: round}
	coordinator := NewDecisionBatchCoordinator(repo)
	coordinator.now = func() time.Time { return now }

	items := []DecisionBatchItemInput{{
		ParticipantID: "p1", Status: domain.DecisionApprove, IdempotencyKey: "idem-1",
	}}

	first, err := coordinator.Record(context.Background(), "round-1", items)
	if err != nil {
		t.Fatalf("first record: %v", err)
	}
	if !first.Items[0].Success || first.HasFailures {
		t.Fatalf("first record result = %#v", first)
	}
	originalID := first.Items[0].DecisionID
	if originalID == "" {
		t.Fatal("first record produced no decision id")
	}
	savedBefore := len(repo.saved)
	versionBefore := round.Version
	findBefore := repo.findHits

	// Retry with the exact same participant and idempotency key.
	retry, err := coordinator.Record(context.Background(), "round-1", items)
	if err != nil {
		t.Fatalf("retry record: %v", err)
	}
	if len(retry.Items) != 1 || !retry.Items[0].Success || retry.HasFailures {
		t.Fatalf("retry result = %#v, want single success item", retry)
	}
	if retry.Items[0].DecisionID != originalID {
		t.Fatalf("retry returned %q, want the original decision id %q", retry.Items[0].DecisionID, originalID)
	}
	if len(repo.saved) != savedBefore {
		t.Fatalf("retry saved a new decision: saved %d, want %d", len(repo.saved), savedBefore)
	}
	if repo.saveHits != savedBefore {
		t.Fatalf("retry called SaveDecision %d times, want %d (state must be unchanged)", repo.saveHits, savedBefore)
	}
	if round.Version != versionBefore {
		t.Fatalf("round version bumped on duplicate retry: got %d want %d", round.Version, versionBefore)
	}
	if repo.findHits != findBefore+1 {
		t.Fatalf("retry did not consult the idempotency index: findHits %d, want %d", repo.findHits, findBefore+1)
	}
}

// TestDecisionBatchRecordRejectsCrossParticipantKeyReuse guards the scope of
// the idempotency key: the same key reused by a different participant is not a
// legitimate retry, it is a collision and must fail rather than silently return
// the other participant's decision.
func TestDecisionBatchRecordRejectsCrossParticipantKeyReuse(t *testing.T) {
	now := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	round, err := domain.NewRound("round-1", "proposal-1", "revision-1", 1, domain.Summary{Title: "summary"}, []domain.ParticipantSnapshot{
		{ID: "p1", Weight: 1, JoinedAt: now},
		{ID: "p2", Weight: 1, JoinedAt: now},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	repo := &roundScopedDecisionRepo{round: round}
	coordinator := NewDecisionBatchCoordinator(repo)
	coordinator.now = func() time.Time { return now }

	first, err := coordinator.Record(context.Background(), "round-1", []DecisionBatchItemInput{{
		ParticipantID: "p1", Status: domain.DecisionApprove, IdempotencyKey: "shared-key",
	}})
	if err != nil {
		t.Fatalf("first record: %v", err)
	}
	if !first.Items[0].Success {
		t.Fatalf("first record result = %#v", first)
	}

	// A second participant reusing the same key in the same round is a collision.
	collide, err := coordinator.Record(context.Background(), "round-1", []DecisionBatchItemInput{{
		ParticipantID: "p2", Status: domain.DecisionApprove, IdempotencyKey: "shared-key",
	}})
	if err != nil {
		t.Fatalf("collision record: %v", err)
	}
	if !collide.HasFailures || collide.Items[0].Success {
		t.Fatalf("cross-participant key reuse should fail, result = %#v", collide)
	}
}
