package domain

import "time"

type Decision struct {
	Entity
	RoundID        string
	ParticipantID  string
	Verdict        DecisionVerdict
	Conditions     []Condition
	IdempotencyKey string
}

func NewDecision(id, roundID, participantID string, verdict DecisionVerdict, idempotencyKey string, conditions []Condition, now time.Time) (*Decision, error) {
	if id == "" || roundID == "" || participantID == "" || idempotencyKey == "" {
		return nil, ErrInvalidArgument
	}
	if !verdict.Valid() {
		return nil, ErrInvalidArgument
	}
	return &Decision{
		Entity:         Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		RoundID:        roundID,
		ParticipantID:  participantID,
		Verdict:        verdict,
		Conditions:     CloneConditions(conditions),
		IdempotencyKey: idempotencyKey,
	}, nil
}

func (d *Decision) DeepCopy() *Decision {
	if d == nil {
		return nil
	}
	cp := *d
	cp.Conditions = CloneConditions(d.Conditions)
	return &cp
}
