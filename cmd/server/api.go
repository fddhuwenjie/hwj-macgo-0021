package main

import (
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type approvalParticipant struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	Verdict    string    `json:"verdict"`
	Condition  string    `json:"condition,omitempty"`
	Deadline   time.Time `json:"deadline"`
	DecidedAt  time.Time `json:"decided_at,omitempty"`
	RiskWeight int       `json:"risk_weight"`
}

type approvalRoundView struct {
	ProposalID     string                `json:"proposal_id"`
	Title          string                `json:"title"`
	RoundID        string                `json:"round_id"`
	RoundNumber    int                   `json:"round_number"`
	FrozenSummary  string                `json:"frozen_summary"`
	State          string                `json:"state"`
	RequiredVotes  int                   `json:"required_votes"`
	EvidenceNodes  int                   `json:"evidence_nodes"`
	EvidenceValid  bool                  `json:"evidence_valid"`
	Participants   []approvalParticipant `json:"participants"`
	LastModifiedAt time.Time             `json:"last_modified_at"`
}

type approvalDashboard struct {
	mu    sync.RWMutex
	round approvalRoundView
}

func newApprovalDashboard(now time.Time) *approvalDashboard {
	return &approvalDashboard{round: approvalRoundView{
		ProposalID:    "PR-2026-104",
		Title:         "核心结算规则调整",
		RoundID:       "ROUND-04",
		RoundNumber:   4,
		FrozenSummary: "9f82c1",
		State:         "collecting_decisions",
		RequiredVotes: 6,
		EvidenceNodes: 18,
		EvidenceValid: true,
		Participants: []approvalParticipant{
			{ID: "finance-01", Name: "王楠", Role: "财务负责人", Verdict: "approved", Deadline: now.Add(2 * time.Hour), DecidedAt: now.Add(-time.Hour), RiskWeight: 3},
			{ID: "legal-03", Name: "李卓", Role: "法务审核", Verdict: "pending", Condition: "需确认责任上限", Deadline: now.Add(30 * time.Minute), RiskWeight: 5},
			{ID: "risk-02", Name: "周敏", Role: "风险控制", Verdict: "adjustment_required", Condition: "补充跨境依据", Deadline: now.Add(20 * time.Hour), DecidedAt: now.Add(-2 * time.Hour), RiskWeight: 5},
			{ID: "owner-01", Name: "陈宇", Role: "提案负责人", Verdict: "approved", Condition: "发布前复核", Deadline: now.Add(24 * time.Hour), DecidedAt: now.Add(-3 * time.Hour), RiskWeight: 2},
		},
		LastModifiedAt: now,
	}}
}

func (d *approvalDashboard) snapshot(status string) approvalRoundView {
	d.mu.RLock()
	defer d.mu.RUnlock()
	view := d.round
	view.Participants = append([]approvalParticipant(nil), d.round.Participants...)
	if status != "" && status != "all" {
		filtered := view.Participants[:0]
		for _, participant := range view.Participants {
			if participant.Verdict == status {
				filtered = append(filtered, participant)
			}
		}
		view.Participants = filtered
	}
	sort.SliceStable(view.Participants, func(i, j int) bool {
		left, right := view.Participants[i], view.Participants[j]
		if left.Verdict == "pending" && right.Verdict != "pending" {
			return true
		}
		if right.Verdict == "pending" && left.Verdict != "pending" {
			return false
		}
		if left.RiskWeight != right.RiskWeight {
			return left.RiskWeight > right.RiskWeight
		}
		if !left.Deadline.Equal(right.Deadline) {
			return left.Deadline.Before(right.Deadline)
		}
		return left.ID < right.ID
	})
	return view
}

func (d *approvalDashboard) handleCurrentRound(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	writeJSON(w, http.StatusOK, d.snapshot(status))
}

func (d *approvalDashboard) handleEvidenceHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	view := d.snapshot("all")
	writeJSON(w, http.StatusOK, map[string]any{
		"round_id":       view.RoundID,
		"frozen_summary": view.FrozenSummary,
		"node_count":     view.EvidenceNodes,
		"chain_valid":    view.EvidenceValid,
		"checked_at":     time.Now().UTC(),
	})
}

func registerApprovalAPI(mux *http.ServeMux, dashboard *approvalDashboard) {
	mux.HandleFunc("/api/v1/rounds/current", dashboard.handleCurrentRound)
	mux.HandleFunc("/api/v1/evidence/health", dashboard.handleEvidenceHealth)
}
