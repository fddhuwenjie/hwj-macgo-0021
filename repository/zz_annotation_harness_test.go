package repository_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/query"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug26(t *testing.T) {
    now := time.Date(2026, 2, 10, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{{ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:now}}
    round, err := domain.NewRound("round-evidence", "proposal-evidence", "revision-evidence", 1, domain.Summary{Title:"evidence"}, participants, now)
    if err != nil { t.Fatal(err) }
    node, err := domain.NewEvidenceNode("evidence1", round.ProposalID, round.ID, "note", "", 1, map[string]string{"owner":"alice"}, now.Add(time.Second))
    if err != nil { t.Fatal(err) }
    repo := repository.NewLocalEvidenceRepository()
    if err := repo.SaveEvidence(context.Background(), node); err != nil { t.Fatal(err) }
    found, err := repo.FindByRound(context.Background(), round.ID); if err != nil { t.Fatal(err) }
    events := query.BuildRoundTimeline(round, found, query.DefaultTimelineOptions())
    for index := range events { if events[index].Kind == query.TimelineEvidence { events[index].Details["owner"] = "mallory" } }
    again, err := repo.FindByRound(context.Background(), round.ID); if err != nil { t.Fatal(err) }
    if len(again) != 1 || again[0].Payload["owner"] != "alice" || !again[0].Verify() { t.Fatalf("stored evidence=%+v", again) }
}

func TestAnnotationControlAnnotationBug26(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
