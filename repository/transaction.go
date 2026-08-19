package repository

import "context"

type RepositoryTx interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type RepositoryTxManager interface {
	Begin(ctx context.Context) (RepositoryTx, error)
}

type repositoryTxContextKey struct{}

func WithTransaction(ctx context.Context, tx RepositoryTx) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, repositoryTxContextKey{}, tx)
}

func TransactionFromContext(ctx context.Context) (RepositoryTx, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(repositoryTxContextKey{}).(RepositoryTx)
	return tx, ok
}
