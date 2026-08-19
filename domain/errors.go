package domain

import "errors"

var (
	ErrInvalidArgument        = errors.New("invalid argument")
	ErrNotFound               = errors.New("not found")
	ErrAlreadyExists          = errors.New("already exists")
	ErrInvalidTransition      = errors.New("invalid transition")
	ErrConcurrentModification = errors.New("concurrent modification")

	ErrProposalNotDraft     = errors.New("proposal not in draft")
	ErrProposalNotSubmitted = errors.New("proposal not submitted")
	ErrProposalNotPending   = errors.New("proposal not pending adjustment")
	ErrProposalApproved     = errors.New("proposal already approved")
	ErrProposalWithdrawn    = errors.New("proposal already withdrawn")

	ErrRoundNotOpen          = errors.New("round not open")
	ErrRoundClosed           = errors.New("round closed")
	ErrDecisionLate          = errors.New("decision is late")
	ErrDecisionDuplicate     = errors.New("decision duplicate")
	ErrParticipantNotInRound = errors.New("participant not in round")

	ErrWithdrawalFailed   = errors.New("withdrawal failed")
	ErrApprovalNotReached = errors.New("approval not reached")
	ErrInvariantViolated  = errors.New("invariant violated")
)
