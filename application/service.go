package application

import (
	"context"
	"errors"
	"time"

	"hwj-macgo-0021/repository"
)

var ErrInvalidInput = errors.New(`application: invalid input`)

type Service struct {
	store repository.Store
}

func NewService(store repository.Store) *Service {
	if store == nil {
		store = repository.NewMemoryStore()
	}
	return &Service{store: store}
}

func (s *Service) Store() repository.Store {
	return s.store
}

func (s *Service) Ping(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

type SubmitProposalInput struct {
	ID string
}

type SubmitProposalResult struct {
	ID string
}

func (s *Service) SubmitProposal(ctx context.Context, in SubmitProposalInput) (*SubmitProposalResult, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if in.ID == `` {
		return nil, ErrInvalidInput
	}
	now := time.Now()
	ent := &repository.Entity{
		ID:        in.ID,
		Type:      `proposal`,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
		Data:      []byte(`ok`),
	}
	if err := s.store.Put(ctx, ent, 0); err != nil {
		return nil, err
	}
	return &SubmitProposalResult{ID: in.ID}, nil
}
