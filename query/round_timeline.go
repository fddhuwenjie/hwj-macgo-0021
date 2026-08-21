package query

import (
	"sort"
	"strings"
	"time"

	"hwj-macgo-0021/domain"
)

// TimelineKind identifies the source of a round history event.
type TimelineKind string

const (
	TimelineDecision TimelineKind = "decision"
	TimelineEvidence TimelineKind = "evidence"
	TimelineRound    TimelineKind = "round"
)

// TimelineEvent is a normalized, read-only event used by history views and
// exports. It deliberately keeps the source identifiers for audit linking.
type TimelineEvent struct {
	ID            string                 `json:"id"`
	RoundID       string                 `json:"round_id"`
	ParticipantID string                 `json:"participant_id,omitempty"`
	Kind          TimelineKind           `json:"kind"`
	Action        string                 `json:"action"`
	Verdict       domain.DecisionVerdict `json:"verdict,omitempty"`
	EventType     string                 `json:"event_type,omitempty"`
	Sequence      int                    `json:"sequence,omitempty"`
	At            time.Time              `json:"at"`
	Details       map[string]string      `json:"details,omitempty"`
}

// TimelineOptions controls stable timeline construction.
type TimelineOptions struct {
	IncludeDecisions bool
	IncludeEvidence  bool
	IncludeRound     bool
	From             time.Time
	Until            time.Time
	Kinds            map[TimelineKind]bool
}

func DefaultTimelineOptions() TimelineOptions {
	return TimelineOptions{
		IncludeDecisions: true,
		IncludeEvidence:  true,
		IncludeRound:     true,
	}
}

// BuildRoundTimeline combines round decisions and evidence nodes into one
// deterministic sequence. Equal timestamps are ordered by kind, sequence and
// ID, avoiding flaky history pages when the clock has coarse precision.
//
// Evidence must be scoped to the round, never the proposal. A proposal can run
// more than one approval round, and each round owns its own evidence chain; a
// proposal-keyed test (node.ProposalID == round.ProposalID) admits evidence
// from later rounds into an earlier round's timeline. Membership is therefore
// gated on RoundID first, and the proposal match is kept only as a defensive
// sanity check for callers that still pass a proposal-scoped slice.
func BuildRoundTimeline(round *domain.Round, evidence []domain.EvidenceNode, options TimelineOptions) []TimelineEvent {
	if round == nil {
		return nil
	}
	if !options.IncludeDecisions && !options.IncludeEvidence && !options.IncludeRound {
		return []TimelineEvent{}
	}
	events := make([]TimelineEvent, 0, len(round.Decisions)+len(evidence)+1)
	if options.IncludeRound && withinWindow(round.CreatedAt, options) {
		events = append(events, TimelineEvent{
			ID: round.ID, RoundID: round.ID, Kind: TimelineRound,
			Action: "round_created", At: round.CreatedAt,
			Details: map[string]string{"proposal_id": round.ProposalID, "revision_id": round.RevisionID},
		})
	}
	if options.IncludeDecisions {
		for _, decision := range round.Decisions {
			if decision.RoundID != round.ID || !withinWindow(decision.UpdatedAt, options) {
				continue
			}
			events = append(events, TimelineEvent{
				ID: decision.ID, RoundID: round.ID, ParticipantID: decision.ParticipantID,
				Kind: TimelineDecision, Action: "decision_recorded", Verdict: decision.Verdict,
				At: decision.UpdatedAt, Details: conditionsDetails(decision.Conditions),
			})
		}
	}
	if options.IncludeEvidence {
		for _, node := range evidence {
			if !evidenceBelongsToRound(node, round) {
				continue
			}
			if !withinWindow(node.CreatedAt, options) {
				continue
			}
			events = append(events, TimelineEvent{
				ID: node.ID, RoundID: round.ID, Kind: TimelineEvidence,
				Action: "evidence_recorded", EventType: node.EventType,
				Sequence: node.Sequence, At: node.CreatedAt,
				Details: cloneDetails(node.Payload),
			})
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return timelineLess(events[i], events[j])
	})
	return events
}

// evidenceBelongsToRound decides whether an evidence node belongs to the given
// round's timeline. RoundID is authoritative: it must match the round. When
// the node carries no RoundID (legacy/proposal-scoped callers), the proposal
// match is accepted so existing data still renders, but the timeline is then
// only as narrow as the slice the caller supplied. Nodes whose RoundID is set
// and differs from the round are rejected outright, which is what stops a
// later round's evidence from leaking into an earlier round.
func evidenceBelongsToRound(node domain.EvidenceNode, round *domain.Round) bool {
	if round == nil {
		return false
	}
	if node.RoundID != "" {
		return node.RoundID == round.ID
	}
	return node.ProposalID != "" && node.ProposalID == round.ProposalID
}

func withinWindow(at time.Time, options TimelineOptions) bool {
	if !options.From.IsZero() && at.Before(options.From) {
		return false
	}
	if !options.Until.IsZero() && at.After(options.Until) {
		return false
	}
	return true
}

func timelineKindOrder(kind TimelineKind) int {
	switch kind {
	case TimelineRound:
		return 0
	case TimelineEvidence:
		return 1
	case TimelineDecision:
		return 2
	default:
		return 3
	}
}

func timelineLess(left, right TimelineEvent) bool {
	if !left.At.Equal(right.At) {
		return left.At.Before(right.At)
	}
	if timelineKindOrder(left.Kind) != timelineKindOrder(right.Kind) {
		return timelineKindOrder(left.Kind) < timelineKindOrder(right.Kind)
	}
	if left.Sequence != right.Sequence {
		return left.Sequence < right.Sequence
	}
	return left.ID < right.ID
}

func cloneDetails(input map[string]string) map[string]string {
	if len(input) == 0 {
		return nil
	}
	output := make(map[string]string, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

func conditionsDetails(conditions []domain.Condition) map[string]string {
	if len(conditions) == 0 {
		return nil
	}
	details := make(map[string]string, len(conditions))
	for index, condition := range conditions {
		key := "condition_" + string(rune('0'+index))
		details[key] = strings.TrimSpace(condition.Text)
	}
	return details
}

// FilterTimeline returns a defensive, deterministic subset of events.
func FilterTimeline(events []TimelineEvent, kind TimelineKind, participantID string) []TimelineEvent {
	filtered := make([]TimelineEvent, 0, len(events))
	for _, event := range events {
		if kind != "" && event.Kind != kind {
			continue
		}
		if participantID != "" && event.ParticipantID != participantID {
			continue
		}
		copyEvent := event
		copyEvent.Details = cloneDetails(event.Details)
		filtered = append(filtered, copyEvent)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return timelineLess(filtered[i], filtered[j])
	})
	return filtered
}

// PageTimeline paginates a timeline after it has been filtered and sorted.
func PageTimeline(events []TimelineEvent, page, pageSize int) (Paged[TimelineEvent], error) {
	return Paginate(events, page, pageSize)
}

// TimelineDigest is a compact summary suitable for an API response.
type TimelineDigest struct {
	Total       int            `json:"total"`
	ByKind      map[string]int `json:"by_kind"`
	FirstAt     time.Time      `json:"first_at,omitempty"`
	LastAt      time.Time      `json:"last_at,omitempty"`
	HasEvidence bool           `json:"has_evidence"`
	HasDecision bool           `json:"has_decision"`
}

func SummarizeTimeline(events []TimelineEvent) TimelineDigest {
	digest := TimelineDigest{Total: len(events), ByKind: map[string]int{}}
	if len(events) == 0 {
		return digest
	}
	ordered := append([]TimelineEvent(nil), events...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return timelineLess(ordered[i], ordered[j])
	})
	digest.FirstAt = ordered[0].At
	digest.LastAt = ordered[len(ordered)-1].At
	for _, event := range ordered {
		digest.ByKind[string(event.Kind)]++
		switch event.Kind {
		case TimelineEvidence:
			digest.HasEvidence = true
		case TimelineDecision:
			digest.HasDecision = true
		}
	}
	return digest
}

// ValidateTimeline checks source relationships and deterministic ordering.
func ValidateTimeline(round *domain.Round, events []TimelineEvent) bool {
	if round == nil {
		return len(events) == 0
	}
	var previous *TimelineEvent
	for index := range events {
		event := events[index]
		if event.ID == "" || event.RoundID != round.ID || event.At.IsZero() {
			return false
		}
		if previous != nil && timelineLess(event, *previous) {
			return false
		}
		previous = &event
	}
	return true
}

// ValidateTimelineFromReport is used when the original Round is intentionally
// not retained by a caller that already validated its report.
func ValidateTimelineFromReport(roundID string, events []TimelineEvent) bool {
	if roundID == "" {
		return false
	}
	var previous *TimelineEvent
	for index := range events {
		event := events[index]
		if event.ID == "" || event.RoundID != roundID || event.At.IsZero() {
			return false
		}
		if previous != nil && timelineLess(event, *previous) {
			return false
		}
		previous = &event
	}
	return true
}
