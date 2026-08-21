package application

import (
	"context"
	"errors"
)

type EngineAggregate interface {
	ID() string
	State() string
	Version() int
	Transition(ctx context.Context, target string) error
}

type EngineStore interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	Load(ctx context.Context, id string) (EngineAggregate, error)
	Save(ctx context.Context, agg EngineAggregate) error
}

type Engine struct {
	store EngineStore
	audit func(ctx context.Context, event string, args ...any)
}

func NewEngine(store EngineStore, audit func(ctx context.Context, event string, args ...any)) *Engine {
	if audit == nil {
		audit = func(context.Context, string, ...any) {}
	}
	return &Engine{store: store, audit: audit}
}

func (e *Engine) Submit(ctx context.Context, id string) error {
	return e.transition(ctx, id, "submitted", "submit")
}

func (e *Engine) RequestAdjustment(ctx context.Context, id string) error {
	return e.transition(ctx, id, "needs_adjustment", "request_adjustment")
}

func (e *Engine) Withdraw(ctx context.Context, id string) error {
	return e.transition(ctx, id, "withdrawn", "withdraw")
}

func (e *Engine) Approve(ctx context.Context, id string) error {
	return e.transition(ctx, id, "approved", "approve")
}

func (e *Engine) transition(ctx context.Context, id string, target string, event string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if e == nil || e.store == nil {
		return errors.New("application: nil engine or store")
	}
	return e.store.WithinTransaction(ctx, func(ctx context.Context) error {
		agg, err := e.store.Load(ctx, id)
		if err != nil {
			return err
		}
		if agg.State() == target {
			e.audit(ctx, "application.idempotent", "event", event, "id", id, "state", target)
			return nil
		}
		if err := agg.Transition(ctx, target); err != nil {
			return Wrap(event, "invalid_state", err)
		}
		if err := e.store.Save(ctx, agg); err != nil {
			return Wrap(event, "save", err)
		}
		// The audit must complete synchronously with the transition. Running it
		// in a detached goroutine let the business call return while the audit
		// event was still being written in the background, so callers observed a
		// state change whose audit record did not yet exist. The idempotent
		// branch above already runs its audit inline; do the same here so the
		// transition and its audit are a single, observable unit.
		e.audit(ctx, "application.transitioned", "event", event, "id", id, "state", agg.State(), "target", target)
		return nil
	})
}
