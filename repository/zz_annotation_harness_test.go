package repository_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/domain"
    "hwj-macgo-0021/query"
    "hwj-macgo-0021/repository"
)

func TestAnnotationBug08(t *testing.T) {
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    first, _ := domain.NewEvidenceNode("e1", "p1", "r1", "note", "", 1, map[string]string{"v":"1"}, now)
    second, _ := domain.NewEvidenceNode("e2", "p1", "r2", "note", "", 1, map[string]string{"v":"2"}, now.Add(time.Second))
    repo := repository.NewLocalEvidenceRepository()
    _ = repo.SaveEvidence(context.Background(), first)
    _ = repo.SaveEvidence(context.Background(), second)
    got, err := repo.FindByRound(context.Background(), "r1")
    if err != nil || len(got) != 1 || got[0].ID != "e1" { t.Fatalf("round index=%v err=%v", got, err) }
    round, err := domain.NewRound("r1", "p1", "rev1", 1, domain.Summary{Title:"review"}, []domain.ParticipantSnapshot{{ID:"reviewer", Weight:1, JoinedAt:now}}, now)
    if err != nil { t.Fatal(err) }
    events := query.BuildRoundTimeline(round, []domain.EvidenceNode{*first, *second}, query.TimelineOptions{IncludeEvidence:true})
    if len(events) != 1 || events[0].ID != "e1" { t.Fatalf("timeline=%v", events) }
}

func TestAnnotationControlAnnotationBug08(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
