package domain

import "time"

type ApprovalSnapshot struct {
	Entity
	ProposalID string
	RoundID    string
	RevisionID string
	ApprovedBy []string
	Conditions []Condition
}

func NewApprovalSnapshot(id, proposalID, roundID, revisionID string, approvedBy []string, conditions []Condition, now time.Time) (*ApprovalSnapshot, error) {
	if id == "" || proposalID == "" || roundID == "" || revisionID == "" {
		return nil, ErrInvalidArgument
	}
	return &ApprovalSnapshot{
		Entity:     Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		ProposalID: proposalID,
		RoundID:    roundID,
		RevisionID: revisionID,
		ApprovedBy: append([]string(nil), approvedBy...),
		Conditions: CloneConditions(conditions),
	}, nil
}

// DeepCopy returns an independent copy of the snapshot. The ApprovedBy and
// Conditions slices are duplicated rather than shared so that callers mutating
// a returned snapshot cannot alter the copy held by the repository, and vice
// versa. Sharing these slices across versions lets an in-place edit to a
// returned snapshot rewrite the persisted version without advancing the
// version number, so the two copies must not alias the same backing storage.
func (s *ApprovalSnapshot) DeepCopy() *ApprovalSnapshot {
	if s == nil {
		return nil
	}
	cp := *s
	cp.ApprovedBy = append([]string(nil), s.ApprovedBy...)
	cp.Conditions = CloneConditions(s.Conditions)
	return &cp
}
