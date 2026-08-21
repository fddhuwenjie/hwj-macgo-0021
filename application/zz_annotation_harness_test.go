package application_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/domain"
)

type annotationProposalAggregate struct{ proposal *domain.Proposal }
func (a *annotationProposalAggregate) ID() string { return a.proposal.Entity.ID }
func (a *annotationProposalAggregate) State() string { return string(a.proposal.State) }
func (a *annotationProposalAggregate) Version() int { return int(a.proposal.Entity.Version) }
func (a *annotationProposalAggregate) Transition(_ context.Context, target string) error {
    now := a.proposal.UpdatedAt.Add(time.Second)
    switch target { case "withdrawn": return a.proposal.Withdraw(now); default: return errors.New("unsupported") }
}
type annotationFailStore struct{ agg application.EngineAggregate; saves int }
func (s *annotationFailStore) WithinTransaction(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (s *annotationFailStore) Load(context.Context, string) (application.EngineAggregate, error) { return s.agg, nil }
func (s *annotationFailStore) Save(context.Context, application.EngineAggregate) error { s.saves++; return errors.New("disk unavailable") }

func TestAnnotationBug19(t *testing.T) {
    now := time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)
    p, err := domain.NewProposal("proposal-terminal", now); if err != nil { t.Fatal(err) }
    p.AddRevisionID("revision1", now)
    if err := p.Submit(now.Add(time.Second)); err != nil { t.Fatal(err) }
    if err := p.Approve(now.Add(2*time.Second)); err != nil { t.Fatal(err) }
    store := &annotationFailStore{agg:&annotationProposalAggregate{proposal:p}}
    var audited []string
    engine := application.NewEngine(store, func(_ context.Context, event string, _ ...any) { audited = append(audited, event) })
    err = engine.Withdraw(context.Background(), p.Entity.ID)
    if err == nil { t.Fatal("terminal withdrawal reported success") }
    if p.State != domain.ProposalApproved || store.saves != 0 || len(audited) != 0 {
        t.Fatalf("state=%s saves=%d audit=%v", p.State, store.saves, audited)
    }
}

func TestAnnotationControlAnnotationBug19(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
