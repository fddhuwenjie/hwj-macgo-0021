package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"hwj-macgo-0021/domain"
)

type DecisionBatchRepository interface {
	FindRound(ctx context.Context, roundID string) (*domain.Round, error)
	FindDecisionByIdempotencyKey(ctx context.Context, roundID, key string) (*domain.Decision, error)
	SaveDecision(ctx context.Context, decision *domain.Decision) error
}

type DecisionBatchItemInput struct {
	ParticipantID  string
	Status         interface{}
	Conditions     []domain.Condition
	IdempotencyKey string
}

type DecisionBatchItemResult struct {
	ParticipantID string
	Success       bool
	DecisionID    string
	Error         string
}

type DecisionBatchResult struct {
	Items       []DecisionBatchItemResult
	HasFailures bool
}

type DecisionBatchCoordinator struct {
	repo DecisionBatchRepository
	now  func() time.Time
}

func NewDecisionBatchCoordinator(repo DecisionBatchRepository) *DecisionBatchCoordinator {
	return &DecisionBatchCoordinator{
		repo: repo,
		now:  time.Now,
	}
}

func (c *DecisionBatchCoordinator) Record(ctx context.Context, roundID string, items []DecisionBatchItemInput) (DecisionBatchResult, error) {
	result := DecisionBatchResult{Items: make([]DecisionBatchItemResult, 0, len(items))}
	if ctx == nil {
		return result, errors.New("application: nil context")
	}
	if c == nil || c.repo == nil {
		return result, errors.New("application: nil decision batch repository")
	}
	round, err := c.repo.FindRound(ctx, roundID)
	if err != nil {
		return result, err
	}
	now := c.now()
	for _, item := range items {
		itemResult := DecisionBatchItemResult{ParticipantID: item.ParticipantID}
		if validationErr := validateDecisionInput(round, item); validationErr != nil {
			itemResult.Error = validationErr.Error()
			result.Items = append(result.Items, itemResult)
			result.HasFailures = true
			continue
		}
		if item.IdempotencyKey != "" {
			// Look up the existing decision by round id and idempotency key.
			// A retry from the same participant carries the same key, so it
			// must resolve against the current round rather than against the
			// participant id; otherwise the dedup never matches the prior
			// decision and a duplicate gets recorded.
			existing, lookupErr := c.repo.FindDecisionByIdempotencyKey(ctx, roundID, item.IdempotencyKey)
			if lookupErr == nil && existing != nil {
				if existing.ParticipantID != item.ParticipantID || existing.RoundID != roundID {
					itemResult.Error = domain.ErrDecisionDuplicate.Error()
					result.Items = append(result.Items, itemResult)
					result.HasFailures = true
					continue
				}
				itemResult.Success = true
				itemResult.DecisionID = decisionID(existing)
				result.Items = append(result.Items, itemResult)
				continue
			}
		}
		if err := round.ValidateDecisionTime(now); err != nil {
			itemResult.Error = err.Error()
			result.Items = append(result.Items, itemResult)
			result.HasFailures = true
			continue
		}
		decision, err := c.buildDecision(roundID, item, now)
		if err != nil {
			itemResult.Error = err.Error()
			result.Items = append(result.Items, itemResult)
			result.HasFailures = true
			continue
		}
		if err := c.repo.SaveDecision(ctx, decision); err != nil {
			itemResult.Error = err.Error()
			result.Items = append(result.Items, itemResult)
			result.HasFailures = true
			continue
		}
		itemResult.Success = true
		itemResult.DecisionID = decisionID(decision)
		result.Items = append(result.Items, itemResult)
	}
	return result, nil
}

func validateDecisionInput(round *domain.Round, item DecisionBatchItemInput) error {
	if round == nil {
		return errors.New("application: decision round is missing")
	}
	if item.ParticipantID == "" {
		return errors.New("application: participant id is required")
	}
	if !round.HasParticipant(item.ParticipantID) {
		return domain.ErrParticipantNotInRound
	}
	if item.IdempotencyKey == "" {
		return errors.New("application: idempotency key is required")
	}
	if _, err := decisionVerdict(item.Status); err != nil {
		return err
	}
	return nil
}

func (c *DecisionBatchCoordinator) buildDecision(roundID string, item DecisionBatchItemInput, now time.Time) (*domain.Decision, error) {
	id := newApplicationID("dec", now)
	verdict, err := decisionVerdict(item.Status)
	if err != nil {
		return nil, err
	}
	return domain.NewDecision(id, roundID, item.ParticipantID, verdict, item.IdempotencyKey, item.Conditions, now)
}

func decisionVerdict(value interface{}) (domain.DecisionVerdict, error) {
	switch typed := value.(type) {
	case domain.DecisionVerdict:
		if typed.Valid() {
			return typed, nil
		}
	case string:
		verdict := domain.DecisionVerdict(typed)
		if verdict.Valid() {
			return verdict, nil
		}
	}
	return "", errors.New("application: invalid decision verdict")
}

func newApplicationID(prefix string, now time.Time) string {
	return fmt.Sprintf("%s-%d", prefix, now.UnixNano())
}

func setField(dst reflect.Value, name string, value interface{}) bool {
	if !dst.IsValid() {
		return false
	}
	if dst.Kind() == reflect.Ptr {
		if dst.IsNil() {
			return false
		}
		dst = dst.Elem()
	}
	f := dst.FieldByName(name)
	if !f.IsValid() || !f.CanSet() {
		return false
	}
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return false
	}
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

func setConditionsField(dst reflect.Value, conditions []domain.Condition) bool {
	if !dst.IsValid() {
		return false
	}
	if dst.Kind() == reflect.Ptr {
		dst = dst.Elem()
	}
	f := dst.FieldByName("Conditions")
	if !f.IsValid() || !f.CanSet() || f.Kind() != reflect.Slice {
		return false
	}
	slice := reflect.MakeSlice(f.Type(), len(conditions), len(conditions))
	for i, condition := range conditions {
		cv := reflect.ValueOf(condition)
		if cv.Type().AssignableTo(f.Type().Elem()) {
			slice.Index(i).Set(cv)
		} else if cv.Type().ConvertibleTo(f.Type().Elem()) {
			slice.Index(i).Set(cv.Convert(f.Type().Elem()))
		} else {
			return false
		}
	}
	f.Set(slice)
	return true
}

func decisionID(decision *domain.Decision) string {
	return fieldString(decision, "ID")
}

func fieldString(v interface{}, name string) string {
	if v == nil {
		return ""
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	f := rv.FieldByName(name)
	if f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}
