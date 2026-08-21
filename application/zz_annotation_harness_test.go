package application

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
)

type annotationProposalAggregate struct{ proposal *domain.Proposal }
func (a *annotationProposalAggregate) ID() string { return a.proposal.ID }
func (a *annotationProposalAggregate) State() string { return string(a.proposal.State) }
func (a *annotationProposalAggregate) Version() int { return int(a.proposal.Version) }
func (a *annotationProposalAggregate) Transition(_ context.Context, target string) error {
    now := a.proposal.UpdatedAt.Add(time.Second)
    if target == string(domain.ProposalApproved) { return a.proposal.Approve(now) }
    return domain.ErrInvalidTransition
}
type annotationEngineStore struct{ aggregate EngineAggregate; saves int }
func (s *annotationEngineStore) WithinTransaction(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (s *annotationEngineStore) Load(context.Context, string) (EngineAggregate, error) { return s.aggregate, nil }
func (s *annotationEngineStore) Save(_ context.Context, aggregate EngineAggregate) error { s.aggregate = aggregate; s.saves++; return nil }

func TestAnnotationBug07(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    proposal, err := domain.NewProposal("p1", now)
    if err != nil { t.Fatal(err) }
    proposal.AddRevisionID("rev1", now.Add(time.Second))
    if err := proposal.Submit(now.Add(2*time.Second)); err != nil { t.Fatal(err) }
    store := &annotationEngineStore{aggregate:&annotationProposalAggregate{proposal:proposal}}
    engine := NewEngine(store, nil)
    if err := engine.Approve(context.Background(), "p1"); err != nil { t.Fatal(err) }
    version := proposal.Version
    if err := engine.Approve(context.Background(), "p1"); err != nil { t.Fatalf("idempotent retry=%v", err) }
    if proposal.Version != version || store.saves != 1 { t.Fatalf("version=%d saves=%d", proposal.Version, store.saves) }
}

func TestAnnotationControlAnnotationBug07(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
