package application

import (
    "testing"
    "time"
    "hwj-macgo-0021/query"
)

func TestAnnotationBug12(t *testing.T) {
    at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
    original := &RoundReport{
        Timeline: []query.TimelineEvent{{ID:"e1", RoundID:"r1", Kind:query.TimelineEvidence, At:at, Details:map[string]string{"key":"original"}}},
        Digest: query.TimelineDigest{},
    }
    copied := original.DeepCopy()
    copied.Timeline[0].Details["key"] = "changed"
    if original.Timeline[0].Details["key"] != "original" { t.Fatalf("source timeline mutated=%v", original.Timeline) }
    if copied.Digest.Total != 1 || !copied.Digest.HasEvidence { t.Fatalf("stale digest=%+v", copied.Digest) }
    source := []query.TimelineEvent{{ID:"e2", RoundID:"r1", Kind:query.TimelineEvidence, At:at, Details:map[string]string{"filter":"source"}}}
    filtered := query.FilterTimeline(source, query.TimelineEvidence, "")
    filtered[0].Details["filter"] = "changed"
    if source[0].Details["filter"] != "source" { t.Fatalf("filter alias=%v", source) }
}

func TestAnnotationControlAnnotationBug12(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
