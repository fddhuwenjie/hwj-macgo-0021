package repository

import (
	"context"
	"errors"
	"testing"
)

// fakeTxManager records Commit/Rollback calls so tests can assert transaction
// boundaries without the full MemoryStore.
type fakeTx struct {
	committed  bool
	rolledBack bool
	commitErr  error
}

func (f *fakeTx) Commit(context.Context) error {
	f.committed = true
	return f.commitErr
}

func (f *fakeTx) Rollback(context.Context) error {
	f.rolledBack = true
	return nil
}

type fakeTxManager struct {
	tx *fakeTx
}

func (m *fakeTxManager) Begin(context.Context) (RepositoryTx, error) {
	return m.tx, nil
}

// TestExecuteInTransactionRollsBackAndPropagatesCallbackError guards the
// invariant that a failing transactional callback must roll the transaction
// back and surface the error, rather than committing partial work and
// swallowing the failure.
func TestExecuteInTransactionRollsBackAndPropagatesCallbackError(t *testing.T) {
	tx := &fakeTx{}
	mgr := &fakeTxManager{tx: tx}
	cbErr := errors.New("callback boom")
	err := ExecuteInTransaction(context.Background(), mgr, func(context.Context, RepositoryTx) error {
		return cbErr
	})
	if !errors.Is(err, cbErr) {
		t.Fatalf("err = %v, want callback error %v", err, cbErr)
	}
	if tx.committed {
		t.Fatal("transaction was committed on callback error; expected rollback")
	}
	if !tx.rolledBack {
		t.Fatal("transaction was not rolled back on callback error")
	}
}

// TestExecuteInTransactionCommitsOnSuccess guards the happy path so the fix
// does not break normal commits.
func TestExecuteInTransactionCommitsOnSuccess(t *testing.T) {
	tx := &fakeTx{}
	mgr := &fakeTxManager{tx: tx}
	err := ExecuteInTransaction(context.Background(), mgr, func(context.Context, RepositoryTx) error {
		return nil
	})
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !tx.committed {
		t.Fatal("transaction was not committed on success")
	}
	if tx.rolledBack {
		t.Fatal("transaction was rolled back on success")
	}
}

// TestExecuteInTransactionRollsBackOnCommitFailure guards that a failed
// commit attempts a rollback and propagates the commit error.
func TestExecuteInTransactionRollsBackOnCommitFailure(t *testing.T) {
	tx := &fakeTx{commitErr: errors.New("commit boom")}
	mgr := &fakeTxManager{tx: tx}
	err := ExecuteInTransaction(context.Background(), mgr, func(context.Context, RepositoryTx) error {
		return nil
	})
	if err == nil || err.Error() != "commit boom" {
		t.Fatalf("err = %v, want commit boom", err)
	}
	if !tx.rolledBack {
		t.Fatal("transaction was not rolled back on commit failure")
	}
}
