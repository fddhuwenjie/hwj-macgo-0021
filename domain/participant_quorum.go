package domain

// TotalParticipantWeight sums the frozen weight of every participant in the
// round. It counts per participant so that two participants sharing a role
// each contribute their own weight; it never deduplicates by role.
func (r *Round) TotalParticipantWeight() int {
	if r == nil {
		return 0
	}
	total := 0
	for _, participant := range r.Participants {
		total += normalizedWeight(participant.Weight)
	}
	return total
}

func (r *Round) ParticipantWeight(participantID string) int {
	if r == nil || participantID == "" {
		return 0
	}
	for _, participant := range r.Participants {
		if participant.ID == participantID {
			return normalizedWeight(participant.Weight)
		}
	}
	return 0
}

// QuorumRequirement derives the majority threshold from the frozen participant
// set. It must sum per participant, never per role: two participants sharing a
// role each contribute their own frozen weight. Deduplicating by role would
// silently drop a voter and make the threshold disagree with
// TotalParticipantWeight and with the approved-weight derivation in
// query.RoundHealth, so the displayed approved weight would never match the
// original frozen snapshot.
func (r *Round) QuorumRequirement() int {
	total := r.TotalParticipantWeight()
	if total <= 0 {
		return 0
	}
	return total/2 + 1
}

func (r *Round) HasQuorum(approvedWeight int) bool {
	requirement := r.QuorumRequirement()
	if requirement <= 0 {
		return false
	}
	return approvedWeight >= requirement
}

func normalizedWeight(weight int) int {
	if weight <= 0 {
		return 1
	}
	return weight
}
