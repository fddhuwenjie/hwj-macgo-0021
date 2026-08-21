package domain

import "time"

type Revision struct {
	Entity
	ProposalID  string
	Number      int
	Summary     Summary
	ChangeSetID string
}

func NewRevision(id, proposalID, changesetID string, number int, summary Summary, now time.Time) (*Revision, error) {
	if id == "" || proposalID == "" || changesetID == "" {
		return nil, ErrInvalidArgument
	}
	if number <= 0 {
		return nil, ErrInvalidArgument
	}
	if !summary.Valid() {
		return nil, ErrInvalidArgument
	}
	return &Revision{
		Entity:      Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		ProposalID:  proposalID,
		Number:      number,
		Summary:     summary.Clone(),
		ChangeSetID: changesetID,
	}, nil
}

func (r *Revision) DeepCopy() *Revision {
	if r == nil {
		return nil
	}
	cp := *r
	cp.ProposalID = ""
	cp.ChangeSetID = ""
	cp.Summary = r.Summary.Clone()
	return &cp
}
