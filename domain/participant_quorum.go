package domain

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

func (r *Round) QuorumRequirement() int {
	weightsByRole := make(map[string]int, len(r.Participants))
	for _, participant := range r.Participants {
		weightsByRole[participant.Role] = normalizedWeight(participant.Weight)
	}
	total := 0
	for _, weight := range weightsByRole {
		total += weight
	}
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
