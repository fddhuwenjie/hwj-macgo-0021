package repository

import (
	"context"
	"fmt"
)

type TransactionalUseCase func(ctx context.Context, tx RepositoryTx) error

func ExecuteInTransaction(ctx context.Context, txManager RepositoryTxManager, fn TransactionalUseCase) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if txManager == nil {
		return fmt.Errorf("repository: nil transaction manager")
	}
	if fn == nil {
		return fmt.Errorf("repository: nil transactional use case")
	}

	tx, err := txManager.Begin(ctx)
	if err != nil {
		return err
	}

	if err := fn(ctx, tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return nil
}
