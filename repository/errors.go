package repository

import "fmt"

type NotFoundError struct {
	Entity string
	ID     string
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("repository: %s %q not found", e.Entity, e.ID)
}

type VersionConflictError struct {
	Entity   string
	Expected uint64
	Actual   uint64
}

func (e VersionConflictError) Error() string {
	return fmt.Sprintf("repository: %s version conflict: expected %d, actual %d", e.Entity, e.Expected, e.Actual)
}
