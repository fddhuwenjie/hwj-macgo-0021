package scheduler

import (
	"context"
	"errors"
	"reflect"
	"time"

	"hwj-macgo-0021/domain"
)

type DecisionExpiryRepository interface {
	ListOpenRounds(ctx context.Context) ([]domain.Round, error)
	MarkExpired(ctx context.Context, roundID string) error
}

type DecisionExpiryScanner struct {
	repo DecisionExpiryRepository
	now  func() time.Time
}

func NewDecisionExpiryScanner(repo DecisionExpiryRepository) *DecisionExpiryScanner {
	return &DecisionExpiryScanner{
		repo: repo,
		now:  time.Now,
	}
}

func (s *DecisionExpiryScanner) Scan(ctx context.Context) error {
	if ctx == nil {
		return errors.New("scheduler: nil context")
	}
	if s == nil || s.repo == nil {
		return errors.New("scheduler: nil expiry repository")
	}
	rounds, err := s.repo.ListOpenRounds(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	for i := range rounds {
		round := &rounds[i]
		if round.DeadlineExceeded(now) {
			id := decisionExpiryRoundID(round)
			if id == "" {
				continue
			}
			if err := s.repo.MarkExpired(ctx, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func decisionExpiryRoundID(round *domain.Round) string {
	if round == nil {
		return ""
	}
	v := reflect.ValueOf(round).Elem()
	f := v.FieldByName("ID")
	if f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}
