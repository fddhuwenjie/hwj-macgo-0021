package application

import (
	"errors"
	"fmt"
)

type AppError struct {
	Op   string
	Code string
	Err  error
}

func (e *AppError) Error() string {
	if e == nil {
		return "application: nil error"
	}
	if e.Op != "" && e.Err != nil {
		return fmt.Sprintf("application: %s: %s: %v", e.Code, e.Op, e.Err)
	}
	if e.Op != "" {
		return fmt.Sprintf("application: %s: %s", e.Code, e.Op)
	}
	if e.Err != nil {
		return fmt.Sprintf("application: %s: %v", e.Code, e.Err)
	}
	return fmt.Sprintf("application: %s", e.Code)
}

func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func Wrap(op string, code string, err error) error {
	if err == nil {
		return nil
	}
	return &AppError{Op: op, Code: code, Err: err}
}

func IsCode(err error, code string) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}

var (
	ErrAppConcurrency  = &AppError{Code: "concurrency"}
	ErrAppNotFound     = &AppError{Code: "not_found"}
	ErrAppConflict     = &AppError{Code: "conflict"}
	ErrAppInvalidState = &AppError{Code: "invalid_state"}
)
