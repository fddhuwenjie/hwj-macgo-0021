package query

import (
	"sort"
	"time"

	"hwj-macgo-0021/domain"
)

// ParticipantHealth is the read model used by approval dashboards. It is
// derived from the round snapshot rather than from mutable participant data.
type ParticipantHealth struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Role           string                 `json:"role"`
	Weight         int                    `json:"weight"`
	DecisionCount  int                    `json:"decision_count"`
	Conditions     int                    `json:"conditions"`
	Verdict        domain.DecisionVerdict `json:"verdict,omitempty"`
	Pending        bool                   `json:"pending"`
	LastDecisionAt time.Time              `json:"last_decision_at,omitempty"`
}

// RoundHealth summarizes all material approval state in one deterministic
// object. Consumers can render it, persist it, or compare it between rounds.
type RoundHealth struct {
	RoundID              string              `json:"round_id"`
	ProposalID           string              `json:"proposal_id"`
	RevisionID           string              `json:"revision_id"`
	RoundNumber          int                 `json:"round_number"`
	State                domain.RoundState   `json:"state"`
	AsOf                 time.Time           `json:"as_of"`
	ParticipantCount     int                 `json:"participant_count"`
	DecidedCount         int                 `json:"decided_count"`
	PendingCount         int                 `json:"pending_count"`
	ApprovedCount        int                 `json:"approved_count"`
	ChangesRequested     int                 `json:"changes_requested"`
	RejectedCount        int                 `json:"rejected_count"`
	TotalWeight          int                 `json:"total_weight"`
	ApprovedWeight       int                 `json:"approved_weight"`
	RequiredWeight       int                 `json:"required_weight"`
	QuorumMet            bool                `json:"quorum_met"`
	AllParticipantsDone  bool                `json:"all_participants_done"`
	DuplicateDecisionIDs []string            `json:"duplicate_decision_ids,omitempty"`
	InvalidDecisionIDs   []string            `json:"invalid_decision_ids,omitempty"`
	BlockingParticipant  []string            `json:"blocking_participants,omitempty"`
	Participants         []ParticipantHealth `json:"participants"`
}

// BuildRoundHealth derives a stable report from a frozen round. If a
// participant submitted multiple non-idempotent decisions, only the newest
// decision is the effective verdict while DecisionCount still records the full
// history. This makes retries visible without double-counting votes.
//
// Recency is decided by UpdatedAt, then CreatedAt. When those timestamps tie
// (same or adjacent clock precision) the later retry wins: round.Decisions is
// stored in append order, so a later-arriving decision is the participant's
// newer intent. This isolates history by the latest version and keeps the tie
// stable regardless of clock granularity. Decision IDs are deliberately NOT
// used for recency because they are not monotonic under a coarse or fixed
// clock (collisions collapse the ordering and would otherwise retain the old
// version).
func BuildRoundHealth(round *domain.Round, asOf time.Time) RoundHealth {
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}
	report := RoundHealth{AsOf: asOf.UTC(), Participants: []ParticipantHealth{}}
	if round == nil {
		return report
	}
	report.RoundID = round.ID
	report.ProposalID = round.ProposalID
	report.RevisionID = round.RevisionID
	report.RoundNumber = round.Number
	report.State = round.State
	report.ParticipantCount = len(round.Participants)
	report.TotalWeight = round.TotalParticipantWeight()
	report.RequiredWeight = round.QuorumRequirement()

	participants := make(map[string]int, len(round.Participants))
	for _, snapshot := range round.Participants {
		weight := snapshot.Weight
		if weight <= 0 {
			weight = 1
		}
		view := ParticipantHealth{
			ID: snapshot.ID, Name: snapshot.Name, Role: snapshot.Role,
			Weight: weight, Pending: true,
		}
		report.Participants = append(report.Participants, view)
		participants[snapshot.ID] = len(report.Participants) - 1
	}

	latest := make(map[string]domain.Decision, len(participants))
	for _, decision := range round.Decisions {
		if decision.RoundID != round.ID || decision.ParticipantID == "" {
			report.InvalidDecisionIDs = append(report.InvalidDecisionIDs, decision.ID)
			continue
		}
		participantIndex, known := participants[decision.ParticipantID]
		if !known {
			report.InvalidDecisionIDs = append(report.InvalidDecisionIDs, decision.ID)
			continue
		}
		view := &report.Participants[participantIndex]
		view.DecisionCount++
		view.Conditions += len(decision.Conditions)
		if old, exists := latest[decision.ParticipantID]; exists {
			report.DuplicateDecisionIDs = append(report.DuplicateDecisionIDs, decision.ID)
			// old is the earlier iteration; the incoming decision is the later
			// retry. latestDecision keeps the newer version and, on a timestamp
			// tie, the later retry.
			latest[decision.ParticipantID] = latestDecision(old, decision)
			continue
		}
		latest[decision.ParticipantID] = *decision.DeepCopy()
	}

	for id, decision := range latest {
		view := &report.Participants[participants[id]]
		view.Pending = false
		view.Verdict = decision.Verdict
		view.LastDecisionAt = decision.UpdatedAt
		report.DecidedCount++
		switch decision.Verdict {
		case domain.DecisionApprove:
			report.ApprovedCount++
			report.ApprovedWeight += view.Weight
		case domain.DecisionRequestChanges:
			report.ChangesRequested++
		case domain.DecisionReject:
			report.RejectedCount++
		}
	}

	for _, view := range report.Participants {
		if view.Pending {
			report.BlockingParticipant = append(report.BlockingParticipant, view.ID)
		}
	}
	sort.Strings(report.DuplicateDecisionIDs)
	sort.Strings(report.InvalidDecisionIDs)
	sort.Strings(report.BlockingParticipant)
	sort.SliceStable(report.Participants, func(i, j int) bool {
		return participantHealthLess(report.Participants[i], report.Participants[j])
	})
	report.PendingCount = len(report.BlockingParticipant)
	report.AllParticipantsDone = report.PendingCount == 0 && report.ParticipantCount > 0
	report.QuorumMet = round.HasQuorum(report.ApprovedWeight)
	return report
}

// latestDecision returns the decision that represents the participant's newer
// intent. prior is the decision seen earlier in the iteration; candidate is
// the decision seen later. Because round.Decisions preserves append (retry)
// order, when UpdatedAt and CreatedAt tie, candidate is the later retry and so
// must win. This keeps the effective verdict stable when two versions of the
// same object land at the same or adjacent time.
func latestDecision(prior, candidate domain.Decision) domain.Decision {
	switch {
	case candidate.UpdatedAt.After(prior.UpdatedAt):
		return *candidate.DeepCopy()
	case candidate.UpdatedAt.Before(prior.UpdatedAt):
		return *prior.DeepCopy()
	case candidate.CreatedAt.After(prior.CreatedAt):
		return *candidate.DeepCopy()
	case candidate.CreatedAt.Before(prior.CreatedAt):
		return *prior.DeepCopy()
	default:
		// Timestamps tie: preserve append order, so the later retry wins.
		return *candidate.DeepCopy()
	}
}

func participantHealthLess(left, right ParticipantHealth) bool {
	if left.Pending != right.Pending {
		return left.Pending
	}
	if left.Weight != right.Weight {
		return left.Weight > right.Weight
	}
	if !left.LastDecisionAt.Equal(right.LastDecisionAt) {
		return left.LastDecisionAt.Before(right.LastDecisionAt)
	}
	return left.ID < right.ID
}

// Validate verifies report invariants before a report is exported or cached.
func (r RoundHealth) Validate() bool {
	if r.RoundID == "" || r.ProposalID == "" || r.ParticipantCount < 0 {
		return false
	}
	if r.DecidedCount < 0 || r.PendingCount < 0 || r.DecidedCount+r.PendingCount != r.ParticipantCount {
		return false
	}
	if r.ApprovedCount < 0 || r.ChangesRequested < 0 || r.RejectedCount < 0 {
		return false
	}
	if r.TotalWeight < 0 || r.ApprovedWeight < 0 || r.RequiredWeight < 0 || r.ApprovedWeight > r.TotalWeight {
		return false
	}
	if r.QuorumMet != (r.RequiredWeight > 0 && r.ApprovedWeight >= r.RequiredWeight) {
		return false
	}
	return len(r.Participants) == r.ParticipantCount
}

// PendingParticipants returns a defensive copy of all currently blocking
// participants in deterministic order.
func (r RoundHealth) PendingParticipants() []ParticipantHealth {
	out := make([]ParticipantHealth, 0, r.PendingCount)
	for _, participant := range r.Participants {
		if participant.Pending {
			out = append(out, participant)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return participantHealthLess(out[i], out[j])
	})
	return out
}

// EffectiveDecisions returns one effective decision per participant.
func (r RoundHealth) EffectiveDecisions() []ParticipantHealth {
	out := make([]ParticipantHealth, 0, r.DecidedCount)
	for _, participant := range r.Participants {
		if !participant.Pending {
			out = append(out, participant)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return participantHealthLess(out[i], out[j])
	})
	return out
}

// FilterParticipants creates a deterministic report view without mutating the
// original report. Empty verdict means no verdict filter.
func (r RoundHealth) FilterParticipants(verdict domain.DecisionVerdict, pendingOnly bool) RoundHealth {
	filtered := r
	filtered.Participants = make([]ParticipantHealth, 0, len(r.Participants))
	for _, participant := range r.Participants {
		if pendingOnly && !participant.Pending {
			continue
		}
		if verdict != "" && participant.Verdict != verdict {
			continue
		}
		filtered.Participants = append(filtered.Participants, participant)
	}
	filtered.ParticipantCount = len(filtered.Participants)
	filtered.DecidedCount = 0
	filtered.PendingCount = 0
	filtered.ApprovedCount = 0
	filtered.ChangesRequested = 0
	filtered.RejectedCount = 0
	filtered.ApprovedWeight = 0
	filtered.BlockingParticipant = nil
	for _, participant := range filtered.Participants {
		if participant.Pending {
			filtered.PendingCount++
			filtered.BlockingParticipant = append(filtered.BlockingParticipant, participant.ID)
			continue
		}
		filtered.DecidedCount++
		switch participant.Verdict {
		case domain.DecisionApprove:
			filtered.ApprovedCount++
			filtered.ApprovedWeight += participant.Weight
		case domain.DecisionRequestChanges:
			filtered.ChangesRequested++
		case domain.DecisionReject:
			filtered.RejectedCount++
		}
	}
	filtered.QuorumMet = filtered.RequiredWeight > 0 && filtered.ApprovedWeight >= filtered.RequiredWeight
	filtered.AllParticipantsDone = filtered.PendingCount == 0 && filtered.ParticipantCount > 0
	return filtered
}

// PageParticipants paginates a report view after filtering and sorting. It
// returns an error for negative values and never exposes the backing slice.
func (r RoundHealth) PageParticipants(page, pageSize int) (Paged[ParticipantHealth], error) {
	return Paginate(r.Participants, page, pageSize)
}

// DecisionRatio returns the fraction of the frozen participant set that has
// supplied an effective decision. An empty participant set has ratio zero.
func (r RoundHealth) DecisionRatio() float64 {
	if r.ParticipantCount == 0 {
		return 0
	}
	return float64(r.DecidedCount) / float64(r.ParticipantCount)
}

// ApprovalWeightRatio returns the share of total quorum weight currently
// approving. It is intentionally based on weight, not participant count.
func (r RoundHealth) ApprovalWeightRatio() float64 {
	if r.TotalWeight == 0 {
		return 0
	}
	return float64(r.ApprovedWeight) / float64(r.TotalWeight)
}

// IsBlocked reports whether unresolved participants or explicit negative
// decisions prevent a clean approval result.
func (r RoundHealth) IsBlocked() bool {
	return r.PendingCount > 0 || r.ChangesRequested > 0 || r.RejectedCount > 0
}

// Participant returns a defensive copy of one participant's derived view.
func (r RoundHealth) Participant(id string) (ParticipantHealth, bool) {
	for _, participant := range r.Participants {
		if participant.ID == id {
			return participant, true
		}
	}
	return ParticipantHealth{}, false
}
