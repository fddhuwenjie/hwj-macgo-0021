package query_test

import (
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/query"
)

func TestAnnotationBug24(t *testing.T) {
    now := time.Date(2026, 2, 8, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{{ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:now}}
    round, err := domain.NewRound("round-retry", "proposal-retry", "revision-retry", 1, domain.Summary{Title:"retry history"}, participants, now)
    if err != nil { t.Fatal(err) }
    first, _ := domain.NewDecision("d1", round.ID, "p1", domain.DecisionRequestChanges, "retry-one", nil, now.Add(time.Second))
    second, _ := domain.NewDecision("d2", round.ID, "p1", domain.DecisionApprove, "retry-two", nil, now.Add(2*time.Second))
    if err := round.AddDecision(*first, now.Add(time.Second)); err != nil { t.Fatal(err) }
    if err := round.AddDecision(*second, now.Add(2*time.Second)); err != nil { t.Fatal(err) }
    copied := round.DeepCopy()
    differences := query.DiffRounds(round, copied)
    if len(copied.Decisions) != 2 || len(differences) != 0 { t.Fatalf("decisions=%+v differences=%+v", copied.Decisions, differences) }
}

func TestAnnotationControlAnnotationBug24(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
