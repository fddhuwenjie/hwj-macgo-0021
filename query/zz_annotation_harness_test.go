package query_test

import (
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/query"
)

func TestAnnotationBug18(t *testing.T) {
    now := time.Date(2026, 2, 2, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{
        {ID:"p-heavy", Name:"heavy", Role:"reviewer", Weight:3, JoinedAt:now},
        {ID:"p-light", Name:"light", Role:"reviewer", Weight:1, JoinedAt:now},
    }
    round, err := domain.NewRound("r-weight", "proposal-weight", "revision-weight", 1, domain.Summary{Title:"weighted"}, participants, now)
    if err != nil { t.Fatal(err) }
    decision, err := domain.NewDecision("d-heavy", round.ID, "p-heavy", domain.DecisionApprove, "weight-key-heavy", nil, now.Add(time.Second))
    if err != nil { t.Fatal(err) }
    if err := round.AddDecision(*decision, now.Add(time.Second)); err != nil { t.Fatal(err) }
    light, err := domain.NewDecision("d-light", round.ID, "p-light", domain.DecisionApprove, "weight-key-light", nil, now.Add(2*time.Second))
    if err != nil { t.Fatal(err) }
    if err := round.AddDecision(*light, now.Add(2*time.Second)); err != nil { t.Fatal(err) }
    got := query.BuildRoundHealth(round, now.Add(2*time.Second))
    if !got.Validate() { t.Fatalf("invalid report=%+v", got) }
    if got.TotalWeight != 4 || got.RequiredWeight != 3 || got.ApprovedWeight != 4 || !got.QuorumMet {
        t.Fatalf("weighted quorum=%+v", got)
    }
}

func TestAnnotationControlAnnotationBug18(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
