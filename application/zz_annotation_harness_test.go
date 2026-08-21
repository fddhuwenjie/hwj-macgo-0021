package application

import ("context"; "errors"; "testing"; "time"; "hwj-macgo-0021/domain"; "hwj-macgo-0021/query")
func TestAnnotationBug04(t *testing.T) {
    calls := 0
    runner := NewTransactionRunner(func(ctx context.Context, fn TransactionFunc) error { calls++; return fn(ctx) }, WithRetry(1, 0, func(error) bool { return true }))
    err := runner.Run(context.Background(), func(context.Context) error { if calls < 3 { return errors.New("retry") }; return nil }); if err == nil || calls != 2 { t.Fatalf("retry err=%v calls=%d", err, calls) }
    results, batchErr := ExecuteBatch(context.Background(), []string{"a", "b"}, func(v string) string { return v }, func(_ context.Context, v string) error { if v == "a" { return errors.New("bad") }; return nil })
    if batchErr != nil || len(results) != 2 || results[1].Success != true { t.Fatalf("batch=%v err=%v", results, batchErr) }
    now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    round, _ := domain.NewRound("r", "p", "rev", 1, domain.Summary{Title: "s"}, []domain.ParticipantSnapshot{{ID: "p1", Weight: 2, JoinedAt: now}}, now)
    round.State = domain.RoundClosed
    report := query.BuildRoundHealth(round, now)
    if report.TotalWeight != 2 || report.RequiredWeight != 2 { t.Fatalf("weights=%d/%d", report.TotalWeight, report.RequiredWeight) }
    _ = time.Second
}

func TestAnnotationControlAnnotationBug04(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
