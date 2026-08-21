package repository

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"

	"hwj-macgo-0021/domain"
)

type LocalEvidenceRepository struct {
	mu         sync.RWMutex
	items      map[string]*domain.EvidenceNode
	byProposal map[string][]string
	byRound    map[string][]string
}

func NewLocalEvidenceRepository() *LocalEvidenceRepository {
	return &LocalEvidenceRepository{
		items:      make(map[string]*domain.EvidenceNode),
		byProposal: make(map[string][]string),
		byRound:    make(map[string][]string),
	}
}

func (r *LocalEvidenceRepository) SaveEvidence(ctx context.Context, evidence *domain.EvidenceNode) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if evidence == nil {
		return errors.New("repository: nil evidence")
	}
	cp := copyEvidence(evidence)
	if cp == nil {
		return errors.New("repository: copy evidence failed")
	}
	id := evidenceField(cp, "ID")
	if id == "" {
		return errors.New("repository: evidence ID required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[id] = cp

	proposalID := evidenceField(cp, "ProposalID")
	if proposalID != "" {
		r.byProposal[proposalID] = appendUnique(r.byProposal[proposalID], id)
	}
	roundID := evidenceField(cp, "RoundID")
	if roundID != "" {
		r.byRound[roundID] = appendUnique(r.byRound[roundID], id)
	}
	return nil
}

func (r *LocalEvidenceRepository) FindByProposal(ctx context.Context, proposalID string) ([]domain.EvidenceNode, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.collect(r.byProposal[proposalID]), nil
}

func (r *LocalEvidenceRepository) FindByRound(ctx context.Context, roundID string) ([]domain.EvidenceNode, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.collect(r.byRound[roundID]), nil
}

func (r *LocalEvidenceRepository) collect(ids []string) []domain.EvidenceNode {
	out := make([]domain.EvidenceNode, 0, len(ids))
	for _, id := range ids {
		ev := r.items[id]
		if ev == nil {
			continue
		}
		cp := *ev
		// The struct copy above shares the Payload map header with the stored
		// node. Callers mutate the returned details; without a deep copy they
		// would write through to the store, invalidating the evidence hash and
		// surfacing the rewritten payload on the next read.
		cp.Payload = domain.CloneStringMap(ev.Payload)
		out = append(out, cp)
	}
	return out
}

func appendUnique(ids []string, id string) []string {
	for _, existing := range ids {
		if existing == id {
			return ids
		}
	}
	return append(ids, id)
}

func copyEvidence(src *domain.EvidenceNode) *domain.EvidenceNode {
	if src == nil {
		return nil
	}
	data, err := json.Marshal(src)
	if err != nil {
		return nil
	}
	var dst domain.EvidenceNode
	if err := json.Unmarshal(data, &dst); err != nil {
		return nil
	}
	return &dst
}

func evidenceField(v *domain.EvidenceNode, name string) string {
	if v == nil {
		return ""
	}
	rv := reflect.ValueOf(v).Elem()
	f := rv.FieldByName(name)
	if f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}
