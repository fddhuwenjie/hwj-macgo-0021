package application

import (
	"context"
	"errors"
	"time"

	"hwj-macgo-0021/domain"
	"hwj-macgo-0021/query"
)

var (
	ErrNilRoundReport     = errors.New("application: nil round report input")
	ErrInvalidRoundReport = errors.New("application: invalid round report")
)

// RoundReport is the application read model for approval dashboards and
// exports. The service keeps derivation in one place so HTTP, CLI and offline
// checks cannot disagree about quorum or pending participants.
type RoundReport struct {
	Health   query.RoundHealth     `json:"health"`
	Timeline []query.TimelineEvent `json:"timeline"`
	Digest   query.TimelineDigest  `json:"timeline_digest"`
}

type RoundReportOptions struct {
	Timeline query.TimelineOptions
	From     time.Time
	Until    time.Time
}

func DefaultRoundReportOptions() RoundReportOptions {
	return RoundReportOptions{Timeline: query.DefaultTimelineOptions()}
}

// BuildRoundReport is context-aware even though derivation is in-memory. This
// lets callers stop an expensive export before serializing a large timeline.
func BuildRoundReport(ctx context.Context, round *domain.Round, evidence []domain.EvidenceNode, now time.Time, options RoundReportOptions) (*RoundReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if round == nil {
		return nil, ErrNilRoundReport
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if !options.Timeline.IncludeDecisions && !options.Timeline.IncludeEvidence && !options.Timeline.IncludeRound {
		options.Timeline = query.DefaultTimelineOptions()
	}
	if options.Timeline.From.IsZero() && !options.From.IsZero() {
		options.Timeline.From = options.From
	}
	if options.Timeline.Until.IsZero() && !options.Until.IsZero() {
		options.Timeline.Until = options.Until
	}
	health := query.BuildRoundHealth(round, now)
	if !health.Validate() {
		return nil, ErrInvalidRoundReport
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	timeline := query.BuildRoundTimeline(round, evidence, options.Timeline)
	if !query.ValidateTimeline(round, timeline) {
		return nil, ErrInvalidRoundReport
	}
	digest := query.SummarizeTimeline(timeline)
	// The digest and the application check share one contract: every
	// event-kind tally must sum to Total. Without this guard a per-kind
	// count could silently drop below Total while Validate still passes.
	if !digest.Validate() {
		return nil, ErrInvalidRoundReport
	}
	return &RoundReport{
		Health:   health,
		Timeline: append([]query.TimelineEvent(nil), timeline...),
		Digest:   digest,
	}, nil
}

func (r *RoundReport) DeepCopy() *RoundReport {
	if r == nil {
		return nil
	}
	cp := *r
	cp.Health = r.Health.FilterParticipants("", false)
	cp.Timeline = query.FilterTimeline(r.Timeline, "", "")
	cp.Digest = query.SummarizeTimeline(cp.Timeline)
	return &cp
}

func (r RoundReport) Validate() bool {
	expectedDigest := query.SummarizeTimeline(r.Timeline)
	// Re-derive the digest and require the stored digest to match it exactly
	// AND that per-kind counts sum to Total. The first clause catches a digest
	// that drifted from the timeline; the second closes the contract between
	// derivation and this check so neither side can silently lie.
	return r.Health.Validate() &&
		query.ValidateTimelineFromReport(r.Health.RoundID, r.Timeline) &&
		r.Digest.Equal(expectedDigest) &&
		expectedDigest.Validate()
}

// PageTimeline is the common application entry point for APIs that expose a
// large history. It deliberately pages after validation and never mutates the
// report.
func (r RoundReport) PageTimeline(page, pageSize int) (query.Paged[query.TimelineEvent], error) {
	if !r.Validate() {
		return query.Paged[query.TimelineEvent]{}, ErrInvalidRoundReport
	}
	return query.PageTimeline(r.Timeline, page, pageSize)
}

// PendingParticipants returns the current blockers in a defensive slice.
func (r RoundReport) PendingParticipants() []query.ParticipantHealth {
	return r.Health.PendingParticipants()
}
