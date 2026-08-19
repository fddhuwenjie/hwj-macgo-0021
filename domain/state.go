package domain

type ProposalState string

const (
	ProposalDraft             ProposalState = "draft"
	ProposalSubmitted         ProposalState = "submitted"
	ProposalPendingAdjustment ProposalState = "pending_adjustment"
	ProposalApproved          ProposalState = "approved"
	ProposalWithdrawn         ProposalState = "withdrawn"
)

func (s ProposalState) Valid() bool {
	switch s {
	case ProposalDraft, ProposalSubmitted, ProposalPendingAdjustment, ProposalApproved, ProposalWithdrawn:
		return true
	default:
		return false
	}
}

type RoundState string

const (
	RoundOpen      RoundState = "open"
	RoundClosed    RoundState = "closed"
	RoundCancelled RoundState = "cancelled"
)

func (s RoundState) Valid() bool {
	switch s {
	case RoundOpen, RoundClosed, RoundCancelled:
		return true
	default:
		return false
	}
}

type DecisionVerdict string

const (
	DecisionApprove        DecisionVerdict = "approve"
	DecisionRequestChanges DecisionVerdict = "request_changes"
	DecisionReject         DecisionVerdict = "reject"
)

func (d DecisionVerdict) Valid() bool {
	switch d {
	case DecisionApprove, DecisionRequestChanges, DecisionReject:
		return true
	default:
		return false
	}
}

func (d DecisionVerdict) IsApproval() bool { return d == DecisionApprove }
