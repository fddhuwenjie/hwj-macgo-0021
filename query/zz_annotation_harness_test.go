package query

import ("testing"; "time"; "hwj-macgo-0021/domain")
type genItem struct{ ID string; Gen int }
func TestAnnotationBug03(t *testing.T) {
    got := LatestByGeneration([]genItem{{"same", 1}, {"same", 2}}, func(v genItem) string { return v.ID }, func(v genItem) int { return v.Gen })
    if got["same"].Gen != 2 { t.Fatalf("latest=%v", got) }
    now := time.Date(2026,1,1,0,0,0,0,time.UTC)
    round, _ := domain.NewRound("r", "p", "rev", 1, domain.Summary{Title:"s"}, []domain.ParticipantSnapshot{{ID:"p1", Weight:1, JoinedAt:now}}, now)
    d1, _ := domain.NewDecision("d1", "r", "p1", domain.DecisionApprove, "i1", nil, now)
    d2, _ := domain.NewDecision("d2", "r", "p1", domain.DecisionReject, "i2", nil, now)
    round.Decisions = []domain.Decision{*d1, *d2}
    report := BuildRoundHealth(round, now)
    if report.Participants[0].Verdict != domain.DecisionReject { t.Fatalf("health=%v", report.Participants) }
}

func TestAnnotationControlAnnotationBug03(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
