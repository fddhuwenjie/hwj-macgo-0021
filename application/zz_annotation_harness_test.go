package application_test

import (
    "context"
    "errors"
    "reflect"
    "testing"
    "hwj-macgo-0021/application"
    "hwj-macgo-0021/repository"
)

type annotationTx struct{ commits, rollbacks int }
func (t *annotationTx) Commit(context.Context) error { t.commits++; return nil }
func (t *annotationTx) Rollback(context.Context) error { t.rollbacks++; return nil }
type annotationTxManager struct{ tx *annotationTx }
func (m annotationTxManager) Begin(context.Context) (repository.RepositoryTx, error) { return m.tx, nil }

func TestAnnotationBug10(t *testing.T) {
    boom := errors.New("final step failed")
    events := []string{}
    step := func(name string) application.Step { return application.Step{Name:name, Run:func(context.Context) error { events = append(events, "run-"+name); return nil }, Undo:func(context.Context) error { events = append(events, "undo-"+name); return nil }} }
    steps := []application.Step{step("one"), step("two"), {Name:"three", Run:func(context.Context) error { return boom }}}
    if err := application.RunSteps(context.Background(), steps); !errors.Is(err, boom) { t.Fatalf("run error=%v", err) }
    want := []string{"run-one", "run-two", "undo-two", "undo-one"}
    if !reflect.DeepEqual(events, want) { t.Fatalf("compensation=%v", events) }
    tx := &annotationTx{}
    err := repository.ExecuteInTransaction(context.Background(), annotationTxManager{tx:tx}, func(context.Context, repository.RepositoryTx) error { return boom })
    if !errors.Is(err, boom) || tx.commits != 0 || tx.rollbacks != 1 { t.Fatalf("err=%v commits=%d rollbacks=%d", err, tx.commits, tx.rollbacks) }
}

func TestAnnotationControlAnnotationBug10(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
