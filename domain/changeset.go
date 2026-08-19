package domain

import "time"

type ChangeSet struct {
	Entity
	RevisionID string
	Diff       string
}

func NewChangeSet(id, revisionID, diff string, now time.Time) (*ChangeSet, error) {
	if id == "" || revisionID == "" {
		return nil, ErrInvalidArgument
	}
	return &ChangeSet{
		Entity:     Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		RevisionID: revisionID,
		Diff:       diff,
	}, nil
}

func (c *ChangeSet) DeepCopy() *ChangeSet {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}
