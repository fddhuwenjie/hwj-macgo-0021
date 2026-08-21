package application_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/domain"
)

type annotationAdjustmentAggregate struct{ proposal *domain.Proposal }
func (a *annotationAdjustmentAggregate) ID() string { return a.proposal.Entity.ID }
func (a *annotationAdjustmentAggregate) State() string { return string(a.proposal.State) }
func (a *annotationAdjustmentAggregate) Version() int { return int(a.proposal.Entity.Version) }
func (a *annotationAdjustmentAggregate) Transition(_ context.Context, target string) error {
    now := a.proposal.UpdatedAt.Add(time.Second)
    switch target {
    case "needs_adjustment", string(domain.ProposalPendingAdjustment): return a.proposal.RequestAdjustment(now)
    case "withdrawn": return a.proposal.Withdraw(now)
    default: return errors.New("unsupported target")
    }
}
type annotationAdjustmentStore struct{ agg application.EngineAggregate; saves int }
func (s *annotationAdjustmentStore) WithinTransaction(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (s *annotationAdjustmentStore) Load(context.Context, string) (application.EngineAggregate, error) { return s.agg, nil }
func (s *annotationAdjustmentStore) Save(context.Context, application.EngineAggregate) error { s.saves++; return nil }

func TestAnnotationBug25(t *testing.T) {
    now := time.Date(2026, 2, 9, 10, 0, 0, 0, time.UTC)
    p, err := domain.NewProposal("proposal-adjust", now); if err != nil { t.Fatal(err) }
    p.AddRevisionID("revision1", now.Add(time.Second)); p.AddRoundID("round1", now.Add(2*time.Second))
    if err := p.Submit(now.Add(3*time.Second)); err != nil { t.Fatal(err) }
    store := &annotationAdjustmentStore{agg:&annotationAdjustmentAggregate{proposal:p}}
    engine := application.NewEngine(store, nil)
    if err := engine.RequestAdjustment(context.Background(), p.Entity.ID); err != nil { t.Fatal(err) }
    if p.State != domain.ProposalPendingAdjustment || p.CurrentRevisionID != "revision1" || len(p.RevisionIDs) != 1 || len(p.RoundIDs) != 1 || !p.UpdatedAt.After(p.CreatedAt) || store.saves != 1 {
        t.Fatalf("proposal=%+v saves=%d", p, store.saves)
    }
}

func TestAnnotationControlAnnotationBug25(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
