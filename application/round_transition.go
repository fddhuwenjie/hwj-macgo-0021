package application

import (
	"context"
	"errors"
	"reflect"
	"time"

	"hwj-macgo-0021/domain"
)

type RoundTransitionRepository interface {
	FindProposal(ctx context.Context, proposalID string) (*domain.Proposal, error)
	SaveRound(ctx context.Context, round *domain.Round) error
	SaveProposal(ctx context.Context, proposal *domain.Proposal) error
}

type RoundTransitionService struct {
	repo RoundTransitionRepository
	now  func() time.Time
}

func NewRoundTransitionService(repo RoundTransitionRepository) *RoundTransitionService {
	return &RoundTransitionService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *RoundTransitionService) CreateNextRound(ctx context.Context, proposalID string, revisionID string) (*domain.Round, error) {
	if ctx == nil {
		return nil, errors.New("application: nil context")
	}
	if s == nil || s.repo == nil {
		return nil, errors.New("application: nil round transition repository")
	}
	proposal, err := s.repo.FindProposal(ctx, proposalID)
	if err != nil {
		return nil, err
	}
	if proposal == nil {
		return nil, errors.New("application: proposal not found")
	}

	now := s.now()
	round, err := s.buildRound(proposalID, revisionID, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveRound(ctx, round); err != nil {
		return nil, err
	}

	currentRoundID := roundID(round)
	_ = setField(reflect.ValueOf(proposal).Elem(), "CurrentRoundID", currentRoundID)
	if err := s.repo.SaveProposal(ctx, proposal); err != nil {
		return nil, err
	}
	return round, nil
}

func (s *RoundTransitionService) buildRound(proposalID string, revisionID string, now time.Time) (*domain.Round, error) {
	round := reflect.New(reflect.TypeOf(domain.Round{})).Elem()
	id := newApplicationID("rnd", now)
	if !setField(round, "ID", id) {
		return nil, errors.New("application: cannot set round ID")
	}
	if !setField(round, "ProposalID", proposalID) {
		return nil, errors.New("application: cannot set round proposal id")
	}
	if !setField(round, "RevisionID", revisionID) {
		return nil, errors.New("application: cannot set round revision id")
	}
	if !setField(round, "CreatedAt", now) {
		return nil, errors.New("application: cannot set round created at")
	}
	if !setField(round, "UpdatedAt", now) {
		return nil, errors.New("application: cannot set round updated at")
	}
	_ = setStringField(round, "Status", "open")
	return round.Addr().Interface().(*domain.Round), nil
}

func setStringField(dst reflect.Value, name string, value string) bool {
	if !dst.IsValid() {
		return false
	}
	if dst.Kind() == reflect.Ptr {
		dst = dst.Elem()
	}
	f := dst.FieldByName(name)
	if !f.IsValid() || !f.CanSet() {
		return false
	}
	v := reflect.ValueOf(value)
	if v.Type().AssignableTo(f.Type()) {
		f.Set(v)
		return true
	}
	if v.Type().ConvertibleTo(f.Type()) {
		f.Set(v.Convert(f.Type()))
		return true
	}
	return false
}

func roundID(round *domain.Round) string {
	return fieldString(round, "ID")
}
