package query_test

import (
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/query"
)

func TestAnnotationBug20(t *testing.T) {
    now := time.Date(2026, 2, 4, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{{ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:now}}
    round, err := domain.NewRound("round-copy", "proposal-copy", "revision-copy", 1, domain.Summary{Title:"copy"}, participants, now)
    if err != nil { t.Fatal(err) }
    d, err := domain.NewDecision("d-copy", round.ID, "p1", domain.DecisionApprove, "copy-key", nil, now.Add(time.Second))
    if err != nil { t.Fatal(err) }
    if err := round.AddDecision(*d, now.Add(time.Second)); err != nil { t.Fatal(err) }
    copied := round.DeepCopy()
    if copied.Decisions[0].RoundID != round.ID { t.Fatalf("decision link=%q", copied.Decisions[0].RoundID) }
    got := query.BuildRoundHealth(copied, now.Add(2*time.Second))
    if got.DecidedCount != 1 || len(got.InvalidDecisionIDs) != 0 { t.Fatalf("health=%+v", got) }
}

func TestAnnotationControlAnnotationBug20(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
