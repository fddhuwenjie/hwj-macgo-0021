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
	// Preserve ProposalID and ChangeSetID: a staged revision copy must keep
	// its proposal and changeset associations. Blank-copying them dropped the
	// links between a revision and its proposal/changeset, breaking the
	// evidence chain on the work copy.
	cp.Summary = r.Summary.Clone()
	return &cp
}
