package application

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"hwj-macgo-0021/domain"
)

// proposalAdapter exposes a domain.Proposal through the EngineAggregate
// interface the Engine operates on. The transition it performs is delegated
// straight back to the domain state machine, which is the contract the engine
// relies on.
type proposalAdapter struct {
	*domain.Proposal
	now func() time.Time
}

func (a *proposalAdapter) ID() string      { return a.Proposal.Entity.ID }
func (a *proposalAdapter) State() string   { return string(a.Proposal.State) }
func (a *proposalAdapter) Version() int     { return int(a.Proposal.Entity.Version) }

func (a *proposalAdapter) Transition(ctx context.Context, target string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	now := a.now()
	switch domain.ProposalState(target) {
	case domain.ProposalSubmitted:
		return a.Proposal.Submit(now)
	case domain.ProposalPendingAdjustment:
		return a.Proposal.RequestAdjustment(now)
	case domain.ProposalApproved:
		return a.Proposal.Approve(now)
	case domain.ProposalWithdrawn:
		return a.Proposal.Withdraw(now)
	default:
		return errors.New("application: unknown target state")
	}
}

type engineMemoryStore struct {
	mu     sync.Mutex
	now    func() time.Time
	items  map[string]*domain.Proposal
	audit  []auditRecord
	saveOK bool
}

type auditRecord struct {
	event string
	args  []any
}

func newEngineMemoryStore(now func() time.Time) *engineMemoryStore {
	return &engineMemoryStore{now: now, items: map[string]*domain.Proposal{}, saveOK: true}
}

func (s *engineMemoryStore) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return fn(ctx)
}

func (s *engineMemoryStore) Load(_ context.Context, id string) (EngineAggregate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[id]
	if !ok {
		return nil, ErrAppNotFound
	}
	return &proposalAdapter{Proposal: p.DeepCopy(), now: s.now}, nil
}

func (s *engineMemoryStore) Save(_ context.Context, agg EngineAggregate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := agg.(*proposalAdapter)
	if !ok {
		return errors.New("application: unexpected aggregate type")
	}
	s.items[a.ID()] = a.Proposal.DeepCopy()
	return nil
}

func newSubmittedProposal(t *testing.T, id string, now time.Time) *domain.Proposal {
	t.Helper()
	p, err := domain.NewProposal(id, now)
	if err != nil {
		t.Fatal(err)
	}
	p.AddRevisionID(id+"-rev-1", now.Add(time.Second))
	if err := p.Submit(now.Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEngineRequestAdjustmentMapsToPendingAdjustment(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	now := created.Add(time.Minute)
	store := newEngineMemoryStore(func() time.Time { return now })
	store.items["prop-1"] = newSubmittedProposal(t, "prop-1", created)

	var events []auditRecord
	engine := NewEngine(store, func(_ context.Context, event string, args ...any) {
		events = append(events, auditRecord{event: event, args: args})
	})

	if err := engine.RequestAdjustment(context.Background(), "prop-1"); err != nil {
		t.Fatalf("RequestAdjustment: %v", err)
	}

	saved := store.items["prop-1"]
	if saved.State != domain.ProposalPendingAdjustment {
		t.Fatalf("state after request_adjustment = %q, want %q",
			saved.State, domain.ProposalPendingAdjustment)
	}
	// The previously reported defect landed the adjustment on "withdrawn" and
	// cleared the revision links. Both must hold: pending state + surviving
	// history.
	if saved.CurrentRevisionID != "prop-1-rev-1" || len(saved.RevisionIDs) != 1 {
		t.Fatalf("version associations cleared by request_adjustment: rev=%q revs=%v",
			saved.CurrentRevisionID, saved.RevisionIDs)
	}
	if !saved.UpdatedAt.After(created) {
		t.Fatalf("UpdatedAt = %v, want it advanced past creation %v", saved.UpdatedAt, created)
	}
	if len(events) == 0 || events[0].event != "application.transitioned" {
		t.Fatalf("audit events = %#v, want a transitioned event", events)
	}
}

func TestEngineRequestAdjustmentIsIdempotentOnPending(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	now := created.Add(time.Minute)
	store := newEngineMemoryStore(func() time.Time { return now })
	p := newSubmittedProposal(t, "prop-2", created)
	if err := p.RequestAdjustment(now); err != nil {
		t.Fatal(err)
	}
	store.items["prop-2"] = p
	versionBefore := p.Entity.Version

	engine := NewEngine(store, func(context.Context, string, ...any) {})
	if err := engine.RequestAdjustment(context.Background(), "prop-2"); err != nil {
		t.Fatalf("second RequestAdjustment: %v", err)
	}
	if store.items["prop-2"].Entity.Version != versionBefore {
		t.Fatalf("idempotent replay bumped version to %d, want %d",
			store.items["prop-2"].Entity.Version, versionBefore)
	}
}

func TestEngineWithdrawPreservesHistoryAndAdvancesTime(t *testing.T) {
	created := time.Date(2026, 8, 21, 9, 0, 0, 0, time.UTC)
	now := created.Add(2 * time.Minute)
	store := newEngineMemoryStore(func() time.Time { return now })
	p := newSubmittedProposal(t, "prop-3", created)
	p.AddRoundID("round-1", created.Add(3*time.Second))
	store.items["prop-3"] = p

	engine := NewEngine(store, func(context.Context, string, ...any) {})
	if err := engine.Withdraw(context.Background(), "prop-3"); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}

	saved := store.items["prop-3"]
	if saved.State != domain.ProposalWithdrawn {
		t.Fatalf("state = %q, want %q", saved.State, domain.ProposalWithdrawn)
	}
	if saved.CurrentRevisionID != "prop-3-rev-1" {
		t.Fatalf("CurrentRevisionID = %q, want %q", saved.CurrentRevisionID, "prop-3-rev-1")
	}
	if len(saved.RevisionIDs) != 1 || len(saved.RoundIDs) != 1 {
		t.Fatalf("version associations cleared on withdraw: revs=%v rounds=%v",
			saved.RevisionIDs, saved.RoundIDs)
	}
	if !saved.UpdatedAt.After(created) {
		t.Fatalf("UpdatedAt = %v rewound toward creation %v", saved.UpdatedAt, created)
	}
}
