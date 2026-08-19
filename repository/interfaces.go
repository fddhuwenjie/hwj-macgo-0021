package repository

import (
	"context"

	"hwj-macgo-0021/domain"
)

type ProposalRepository interface {
	Save(ctx context.Context, proposal *domain.Proposal) error
	Find(ctx context.Context, id string) (*domain.Proposal, error)
	List(ctx context.Context) ([]*domain.Proposal, error)
}

type RoundRepository interface {
	Save(ctx context.Context, round *domain.Round) error
	Find(ctx context.Context, id string) (*domain.Round, error)
	List(ctx context.Context) ([]*domain.Round, error)
}

type DecisionRepository interface {
	Save(ctx context.Context, decision *domain.Decision) error
	Find(ctx context.Context, id string) (*domain.Decision, error)
	List(ctx context.Context) ([]*domain.Decision, error)
}

type ParticipantRepository interface {
	Save(ctx context.Context, participant *domain.Participant) error
	Find(ctx context.Context, id string) (*domain.Participant, error)
	List(ctx context.Context) ([]*domain.Participant, error)
}

type ChangeSetRepository interface {
	Save(ctx context.Context, changeSet *domain.ChangeSet) error
	Find(ctx context.Context, id string) (*domain.ChangeSet, error)
	List(ctx context.Context) ([]*domain.ChangeSet, error)
}

type ConditionRepository interface {
	Save(ctx context.Context, condition *domain.Condition) error
	Find(ctx context.Context, id string) (*domain.Condition, error)
	List(ctx context.Context) ([]*domain.Condition, error)
}

type EvidenceRepository interface {
	Save(ctx context.Context, evidence *domain.EvidenceNode) error
	Find(ctx context.Context, id string) (*domain.EvidenceNode, error)
	List(ctx context.Context) ([]*domain.EvidenceNode, error)
}

type WithdrawalRepository interface {
	Save(ctx context.Context, withdrawal *domain.Withdrawal) error
	Find(ctx context.Context, id string) (*domain.Withdrawal, error)
	List(ctx context.Context) ([]*domain.Withdrawal, error)
}

type ApprovalSnapshotRepository interface {
	Save(ctx context.Context, snapshot *domain.ApprovalSnapshot) error
	Find(ctx context.Context, id string) (*domain.ApprovalSnapshot, error)
	List(ctx context.Context) ([]*domain.ApprovalSnapshot, error)
}

type RepositoryRegistry interface {
	Proposals() ProposalRepository
	Rounds() RoundRepository
	Decisions() DecisionRepository
	Participants() ParticipantRepository
	ChangeSets() ChangeSetRepository
	Conditions() ConditionRepository
	Evidence() EvidenceRepository
	Withdrawals() WithdrawalRepository
	ApprovalSnapshots() ApprovalSnapshotRepository
}
