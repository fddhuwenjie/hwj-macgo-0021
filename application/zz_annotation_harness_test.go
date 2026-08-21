package application

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
)

type annotationDecisionRepo struct{ round *domain.Round; byKey map[string]*domain.Decision }
func (r *annotationDecisionRepo) FindRound(context.Context, string) (*domain.Round, error) { return r.round, nil }
func (r *annotationDecisionRepo) FindDecisionByIdempotencyKey(_ context.Context, roundID, key string) (*domain.Decision, error) { return r.byKey[roundID+"/"+key], nil }
func (r *annotationDecisionRepo) SaveDecision(_ context.Context, decision *domain.Decision) error {
    if err := r.round.AddDecision(*decision, decision.UpdatedAt); err != nil { return err }
    r.byKey[decision.RoundID+"/"+decision.IdempotencyKey] = decision
    return nil
}

func TestAnnotationBug13(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    round, err := domain.NewRound("r1", "p1", "rev1", 1, domain.Summary{Title:"review"}, []domain.ParticipantSnapshot{{ID:"u1", Weight:1, JoinedAt:now}}, now)
    if err != nil { t.Fatal(err) }
    repo := &annotationDecisionRepo{round:round, byKey:map[string]*domain.Decision{}}
    coordinator := NewDecisionBatchCoordinator(repo); coordinator.now = func() time.Time { return now.Add(time.Second) }
    input := []DecisionBatchItemInput{{ParticipantID:"u1", Status:domain.DecisionApprove, IdempotencyKey:"same"}}
    if result, err := coordinator.Record(context.Background(), "r1", input); err != nil || result.HasFailures { t.Fatalf("first=%+v err=%v", result, err) }
    version := round.Version
    if result, err := coordinator.Record(context.Background(), "r1", input); err != nil || result.HasFailures { t.Fatalf("retry=%+v err=%v", result, err) }
    if len(round.Decisions) != 1 || round.Version != version { t.Fatalf("decisions=%d version=%d", len(round.Decisions), round.Version) }
}

func TestAnnotationControlAnnotationBug13(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
