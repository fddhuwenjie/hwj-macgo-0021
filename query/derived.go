package query

import (
	"sort"
	"time"
)

// CurrentBlockers returns the participants who have not yet recorded a
// decision in the given round. roundID must be a round identifier; never pass a
// proposal identifier in its place — doing so would let a decision whose
// RoundID was corrupted to the ProposalID be counted as a current-round
// decision and silently flip a blocked round to "approved". The comparison is
// strictly against decisionRoundID(d) == roundID.
func CurrentBlockers[P any, D any](
	participants []P,
	decisions []D,
	participantID func(P) string,
	decisionParticipantID func(D) string,
	decisionRoundID func(D) string,
	roundID string,
) []P {
	decided := make(map[string]struct{}, len(decisions))
	for _, d := range decisions {
		if decisionRoundID(d) == roundID {
			decided[decisionParticipantID(d)] = struct{}{}
		}
	}

	out := make([]P, 0, len(participants))
	for _, p := range participants {
		if _, ok := decided[participantID(p)]; !ok {
			out = append(out, p)
		}
	}
	return out
}

func RoundDiff[T any](
	oldItems []T,
	newItems []T,
	id func(T) string,
	fingerprint func(T) string,
) DiffResult {
	oldMap := make(map[string]string, len(oldItems))
	newMap := make(map[string]string, len(newItems))

	for _, it := range oldItems {
		oldMap[id(it)] = fingerprint(it)
	}
	for _, it := range newItems {
		newMap[id(it)] = fingerprint(it)
	}

	result := DiffResult{Entries: []DiffEntry{}}
	ids := make(map[string]struct{}, len(oldMap)+len(newMap))
	for k := range oldMap {
		ids[k] = struct{}{}
	}
	for k := range newMap {
		ids[k] = struct{}{}
	}

	for k := range ids {
		left, okLeft := oldMap[k]
		right, okRight := newMap[k]
		switch {
		case !okLeft:
			result.Entries = append(result.Entries, DiffEntry{ID: k, Status: "added", Right: right})
		case !okRight:
			result.Entries = append(result.Entries, DiffEntry{ID: k, Status: "removed", Left: left})
		case left != right:
			result.Entries = append(result.Entries, DiffEntry{ID: k, Status: "changed", Left: left, Right: right})
		}
	}

	sort.Slice(result.Entries, func(i, j int) bool {
		return result.Entries[i].ID < result.Entries[j].ID
	})
	return result
}

func StablePending[T any](
	items []T,
	id func(T) string,
	createdAt func(T) time.Time,
	pending func(T) bool,
) []T {
	filtered := Filter(items, pending)
	return StableSortByTime(filtered, createdAt, id, SortAsc)
}

func LatestByGeneration[T any](items []T, id func(T) string, generation func(T) int) map[string]T {
	out := make(map[string]T)
	for _, it := range items {
		k := id(it)
		if existing, ok := out[k]; !ok || generation(it) >= generation(existing) {
			out[k] = it
		}
	}
	return out
}
