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
