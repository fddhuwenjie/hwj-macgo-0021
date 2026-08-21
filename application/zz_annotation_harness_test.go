package application_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/domain"
)

func TestAnnotationBug17(t *testing.T) {
    start := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{{ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:start}}
    round, err := domain.NewRound("r1", "proposal1", "revision1", 1, domain.Summary{Title:"window"}, participants, start)
    if err != nil { t.Fatal(err) }
    decision, err := domain.NewDecision("d1", "r1", "p1", domain.DecisionApprove, "key1", nil, start.Add(2*time.Minute))
    if err != nil { t.Fatal(err) }
    if err := round.AddDecision(*decision, start.Add(2*time.Minute)); err != nil { t.Fatal(err) }
    evidence, err := domain.NewEvidenceNode("e1", "proposal1", "r1", "note", "", 1, map[string]string{"phase":"middle"}, start.Add(time.Minute))
    if err != nil { t.Fatal(err) }
    options := application.DefaultRoundReportOptions()
    options.From, options.Until = start, start.Add(2*time.Minute)
    got, err := application.BuildRoundReport(context.Background(), round, []domain.EvidenceNode{*evidence}, start.Add(3*time.Minute), options)
    if err != nil { t.Fatal(err) }
    if len(got.Timeline) != 3 { t.Fatalf("timeline=%+v", got.Timeline) }
    if !got.Digest.FirstAt.Equal(start) || !got.Digest.LastAt.Equal(start.Add(2*time.Minute)) { t.Fatalf("digest=%+v", got.Digest) }
}

func TestAnnotationControlAnnotationBug17(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
