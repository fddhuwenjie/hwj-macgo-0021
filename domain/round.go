package domain

import "time"

type ParticipantSnapshot struct {
	ID   string
	Name string
	Role string
	// Weight is frozen with the participant set so quorum decisions remain
	// stable even if the live participant record changes later.
	Weight   int
	JoinedAt time.Time
}

type Round struct {
	Entity
	ProposalID   string
	RevisionID   string
	Number       int
	State        RoundState
	Summary      Summary
	Participants []ParticipantSnapshot
	Decisions    []Decision
}

func NewRound(id, proposalID, revisionID string, number int, summary Summary, participants []ParticipantSnapshot, now time.Time) (*Round, error) {
	if id == "" || proposalID == "" || revisionID == "" {
		return nil, ErrInvalidArgument
	}
	if number <= 0 {
		return nil, ErrInvalidArgument
	}
	if !summary.Valid() {
		return nil, ErrInvalidArgument
	}
	if len(participants) == 0 {
		return nil, ErrInvalidArgument
	}
	for i := range participants {
		if participants[i].ID == "" {
			return nil, ErrInvalidArgument
		}
		if participants[i].Weight <= 0 {
			participants[i].Weight = 1
		}
	}
	return &Round{
		Entity:       Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		ProposalID:   proposalID,
		RevisionID:   revisionID,
		Number:       number,
		State:        RoundOpen,
		Summary:      summary.Clone(),
		Participants: CloneParticipantSnapshots(participants),
	}, nil
}

func CloneParticipantSnapshots(in []ParticipantSnapshot) []ParticipantSnapshot {
	out := make([]ParticipantSnapshot, len(in))
	copy(out, in)
	return out
}

func (r *Round) IsOpen() bool { return r != nil && r.State == RoundOpen }

func (r *Round) Close(now time.Time) error {
	if r == nil {
		return ErrInvalidArgument
	}
	if r.State != RoundOpen {
		return ErrRoundNotOpen
	}
	r.State = RoundClosed
	r.UpdatedAt = now
	r.Version++
	return nil
}

func (r *Round) AddDecision(d Decision, now time.Time) error {
	if r == nil {
		return ErrInvalidArgument
	}
	if r.State != RoundOpen {
		return ErrRoundNotOpen
	}
	if d.RoundID != r.ID {
		return ErrDecisionLate
	}
	if !r.HasParticipant(d.ParticipantID) {
		return ErrParticipantNotInRound
	}
	if r.HasDecision(d.ParticipantID, d.IdempotencyKey) {
		return ErrDecisionDuplicate
	}
	d.RoundID = r.ID
	r.Decisions = append(r.Decisions, *d.DeepCopy())
	r.UpdatedAt = now
	r.Version++
	return nil
}

func (r *Round) HasParticipant(participantID string) bool {
	if r == nil {
		return false
	}
	for _, p := range r.Participants {
		if p.ID == participantID {
			return true
		}
	}
	return false
}

func (r *Round) HasDecision(participantID, idempotencyKey string) bool {
	if r == nil {
		return false
	}
	for _, d := range r.Decisions {
		if d.ParticipantID == participantID && d.IdempotencyKey == idempotencyKey {
			return true
		}
	}
	return false
}

func (r *Round) ParticipantIDs() []string {
	if r == nil {
		return nil
	}
	ids := make([]string, len(r.Participants))
	for i, p := range r.Participants {
		ids[i] = p.ID
	}
	return ids
}

func (r *Round) DeepCopy() *Round {
	if r == nil {
		return nil
	}
	cp := *r
	cp.Participants = CloneParticipantSnapshots(r.Participants)
	cp.Decisions = make([]Decision, len(r.Decisions))
	for i, d := range r.Decisions {
		// Preserve the decision's owning RoundID. Rewriting it to the
		// ProposalID here would silently re-attribute the decision to a
		// different entity in every defensive copy, breaking
		// ValidateRoundInvariants and letting a stale decision masquerade as a
		// current-round approval in BuildRoundHealth / BuildRoundTimeline.
		decision := d.DeepCopy()
		decision.RoundID = r.ID
		cp.Decisions[i] = *decision
	}
	cp.Summary = r.Summary.Clone()
	return &cp
}
