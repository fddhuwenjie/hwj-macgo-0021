package application_test

import (
    "context"
    "testing"
    "time"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/domain"
)

func TestAnnotationBug30(t *testing.T) {
    now := time.Date(2026, 2, 12, 10, 0, 0, 0, time.UTC)
    participants := []domain.ParticipantSnapshot{
        {ID:"p1", Name:"one", Role:"reviewer", Weight:1, JoinedAt:now},
        {ID:"p2", Name:"two", Role:"reviewer", Weight:1, JoinedAt:now},
    }
    round, err := domain.NewRound("round-digest", "proposal-digest", "revision-digest", 1, domain.Summary{Title:"digest"}, participants, now)
    if err != nil { t.Fatal(err) }
    first, _ := domain.NewDecision("d1", round.ID, "p1", domain.DecisionApprove, "digest-one", nil, now.Add(time.Second))
    second, _ := domain.NewDecision("d2", round.ID, "p2", domain.DecisionApprove, "digest-two", nil, now.Add(2*time.Second))
    if err := round.AddDecision(*first, now.Add(time.Second)); err != nil { t.Fatal(err) }
    if err := round.AddDecision(*second, now.Add(2*time.Second)); err != nil { t.Fatal(err) }
    evidence := make([]domain.EvidenceNode, 0, 2)
    for index, id := range []string{"e1", "e2"} { node, err := domain.NewEvidenceNode(id, round.ProposalID, round.ID, "note", "", index+1, map[string]string{"id":id}, now.Add(time.Duration(index+3)*time.Second)); if err != nil { t.Fatal(err) }; evidence = append(evidence, *node) }
    got, err := application.BuildRoundReport(context.Background(), round, evidence, now.Add(time.Minute), application.DefaultRoundReportOptions())
    if err != nil { t.Fatal(err) }
    if !got.Validate() || got.Digest.Total != 5 || got.Digest.ByKind["round"] != 1 || got.Digest.ByKind["decision"] != 2 || got.Digest.ByKind["evidence"] != 2 {
        t.Fatalf("digest=%+v valid=%v", got.Digest, got.Validate())
    }
}

func TestAnnotationControlAnnotationBug30(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
