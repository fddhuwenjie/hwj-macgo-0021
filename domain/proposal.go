package domain

import "time"

type Proposal struct {
	Entity
	State             ProposalState
	CurrentRevisionID string
	RevisionIDs       []string
	RoundIDs          []string
}

func NewProposal(id string, now time.Time) (*Proposal, error) {
	if id == "" {
		return nil, ErrInvalidArgument
	}
	return &Proposal{
		Entity: Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		State:  ProposalDraft,
	}, nil
}

func (p *Proposal) Submit(now time.Time) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if p.State != ProposalDraft || p.CurrentRevisionID == "" {
		return ErrInvalidTransition
	}
	p.State = ProposalSubmitted
	p.UpdatedAt = now
	p.Version++
	return nil
}

func (p *Proposal) RequestAdjustment(now time.Time) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if p.State != ProposalSubmitted {
		return ErrInvalidTransition
	}
	p.State = ProposalPendingAdjustment
	p.UpdatedAt = now
	p.Version++
	return nil
}

func (p *Proposal) Resubmit(now time.Time) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if p.State != ProposalPendingAdjustment {
		return ErrInvalidTransition
	}
	p.State = ProposalSubmitted
	p.UpdatedAt = now
	p.Version++
	return nil
}

func (p *Proposal) Approve(now time.Time) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if p.State != ProposalSubmitted {
		return ErrInvalidTransition
	}
	p.State = ProposalApproved
	p.UpdatedAt = now
	p.Version++
	return nil
}

// Withdraw retracts the proposal from further approval activity. A withdrawal
// is a terminal state change, not an erasure: the revision and round history
// remain referenced so the evidence chain for every prior round stays intact
// and UpdatedAt moves forward rather than rewinding to creation.
func (p *Proposal) Withdraw(now time.Time) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if p.State == ProposalApproved || p.State == ProposalWithdrawn {
		return ErrInvalidTransition
	}
	p.State = ProposalWithdrawn
	p.UpdatedAt = now
	p.Version++
	return nil
}

func (p *Proposal) AddRevisionID(id string, now time.Time) {
	if p == nil || id == "" {
		return
	}
	for _, v := range p.RevisionIDs {
		if v == id {
			return
		}
	}
	p.RevisionIDs = append(p.RevisionIDs, id)
	p.CurrentRevisionID = id
	p.UpdatedAt = now
	p.Version++
}

func (p *Proposal) AddRoundID(id string, now time.Time) {
	if p == nil || id == "" {
		return
	}
	for _, v := range p.RoundIDs {
		if v == id {
			return
		}
	}
	p.RoundIDs = append(p.RoundIDs, id)
	p.UpdatedAt = now
	p.Version++
}

func (p *Proposal) DeepCopy() *Proposal {
	if p == nil {
		return nil
	}
	cp := *p
	cp.RevisionIDs = append([]string(nil), p.RevisionIDs...)
	cp.RoundIDs = append([]string(nil), p.RoundIDs...)
	return &cp
}
