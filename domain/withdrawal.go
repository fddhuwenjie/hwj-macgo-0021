package domain

import "time"

type Withdrawal struct {
	Entity
	ProposalID string
	Reason     string
}

func NewWithdrawal(id, proposalID, reason string, now time.Time) (*Withdrawal, error) {
	if id == "" || proposalID == "" {
		return nil, ErrInvalidArgument
	}
	return &Withdrawal{
		Entity:     Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		ProposalID: proposalID,
		Reason:     reason,
	}, nil
}

func (w *Withdrawal) DeepCopy() *Withdrawal {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}
