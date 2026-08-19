package domain

import "fmt"

func ValidateProposalInvariants(p *Proposal) error {
	if p == nil {
		return ErrInvalidArgument
	}
	if !p.State.Valid() {
		return fmt.Errorf("%w: invalid proposal state", ErrInvariantViolated)
	}
	if p.State != ProposalDraft && p.CurrentRevisionID == "" {
		return fmt.Errorf("%w: submitted proposal must reference a revision", ErrInvariantViolated)
	}
	return nil
}

func ValidateRoundInvariants(r *Round) error {
	if r == nil {
		return ErrInvalidArgument
	}
	if !r.State.Valid() {
		return fmt.Errorf("%w: invalid round state", ErrInvariantViolated)
	}
	if r.Number <= 0 {
		return fmt.Errorf("%w: round number must be positive", ErrInvariantViolated)
	}
	if len(r.Participants) == 0 {
		return fmt.Errorf("%w: round must freeze participants", ErrInvariantViolated)
	}
	if !r.Summary.Valid() {
		return fmt.Errorf("%w: round must freeze summary", ErrInvariantViolated)
	}
	for _, d := range r.Decisions {
		if d.RoundID != r.ID {
			return fmt.Errorf("%w: decision bound to another round", ErrInvariantViolated)
		}
		if !r.HasParticipant(d.ParticipantID) {
			return fmt.Errorf("%w: decision participant not frozen in round", ErrInvariantViolated)
		}
	}
	return nil
}

func ValidateDecisionAgainstRound(d Decision, r *Round) error {
	if r == nil {
		return ErrInvalidArgument
	}
	if d.RoundID != r.ID {
		return ErrDecisionLate
	}
	if !r.IsOpen() {
		return ErrRoundNotOpen
	}
	if !r.HasParticipant(d.ParticipantID) {
		return ErrParticipantNotInRound
	}
	if r.HasDecision(d.ParticipantID, d.IdempotencyKey) {
		return ErrDecisionDuplicate
	}
	return nil
}

func ApprovalResult(r *Round) (approved, rejected, requestChanges int) {
	if r == nil {
		return 0, 0, 0
	}
	for _, d := range r.Decisions {
		switch d.Verdict {
		case DecisionApprove:
			approved++
		case DecisionReject:
			rejected++
		case DecisionRequestChanges:
			requestChanges++
		}
	}
	return
}

func EvaluateApproval(r *Round) (bool, []Condition, error) {
	if r == nil {
		return false, nil, ErrInvalidArgument
	}
	if r.State != RoundClosed {
		return false, nil, ErrRoundNotOpen
	}
	if err := ValidateRoundInvariants(r); err != nil {
		return false, nil, err
	}
	approved, rejected, _ := ApprovalResult(r)
	if rejected > 0 || approved == 0 {
		return false, nil, nil
	}
	if approved*2 <= len(r.Participants) {
		return false, nil, nil
	}
	var conditions []Condition
	for _, d := range r.Decisions {
		if d.Verdict == DecisionApprove {
			conditions = append(conditions, d.Conditions...)
		}
	}
	return true, CloneConditions(conditions), nil
}
