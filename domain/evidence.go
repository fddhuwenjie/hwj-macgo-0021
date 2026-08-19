package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

type EvidenceNode struct {
	Entity
	ProposalID   string
	RoundID      string
	Sequence     int
	EventType    string
	Payload      map[string]string
	PreviousHash string
	Hash         string
}

func NewEvidenceNode(id, proposalID, roundID, eventType, previousHash string, sequence int, payload map[string]string, now time.Time) (*EvidenceNode, error) {
	if id == "" || proposalID == "" || eventType == "" {
		return nil, ErrInvalidArgument
	}
	n := &EvidenceNode{
		Entity:       Entity{ID: id, Version: 1, CreatedAt: now, UpdatedAt: now},
		ProposalID:   proposalID,
		RoundID:      roundID,
		Sequence:     sequence,
		EventType:    eventType,
		Payload:      CloneStringMap(payload),
		PreviousHash: previousHash,
	}
	n.Hash = n.computeHash()
	return n, nil
}

func CloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (n *EvidenceNode) computeHash() string {
	keys := make([]string, 0, len(n.Payload))
	for k := range n.Payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|%s|%d|%s", n.ID, n.ProposalID, n.RoundID, n.EventType, n.Sequence, n.PreviousHash)
	for _, k := range keys {
		fmt.Fprintf(&b, "|%s=%s", k, n.Payload[k])
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func (n *EvidenceNode) Verify() bool {
	if n == nil {
		return false
	}
	return n.Hash == n.computeHash()
}

func VerifyEvidenceChain(nodes []EvidenceNode) bool {
	var previous string
	for i := range nodes {
		if nodes[i].Sequence != i+1 {
			return false
		}
		if nodes[i].PreviousHash != previous {
			return false
		}
		if !nodes[i].Verify() {
			return false
		}
		previous = nodes[i].Hash
	}
	return true
}
