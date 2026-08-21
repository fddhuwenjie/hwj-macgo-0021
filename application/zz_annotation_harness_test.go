package application_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/domain"
)

func TestAnnotationBug23(t *testing.T) {
    start := time.Date(2026, 2, 7, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{{ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:start}}
    round, err := domain.NewRound("round-page", "proposal-page", "revision-page", 1, domain.Summary{Title:"page"}, participants, start)
    if err != nil { t.Fatal(err) }
    evidence := make([]domain.EvidenceNode, 0, 4)
    for index, id := range []string{"e1", "e2", "e3", "e4"} {
        node, err := domain.NewEvidenceNode(id, round.ProposalID, round.ID, "note", "", index+1, map[string]string{"id":id}, start.Add(time.Duration(index+1)*time.Minute))
        if err != nil { t.Fatal(err) }
        evidence = append(evidence, *node)
    }
    got, err := application.BuildRoundReport(context.Background(), round, evidence, start.Add(10*time.Minute), application.DefaultRoundReportOptions())
    if err != nil { t.Fatal(err) }
    window, err := got.PageTimeline(2, 2); if err != nil { t.Fatal(err) }
    if window.Page.Total != 5 || window.Page.Number != 2 || len(window.Items) != 2 || window.Items[0].ID != "e2" || window.Items[1].ID != "e3" {
        t.Fatalf("window=%+v", window)
    }
}

func TestAnnotationControlAnnotationBug23(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
