package domain

import (
	"errors"
	"reflect"
	"time"
)

var ErrDecisionAfterDeadline = errors.New("domain: decision submitted after round deadline")

func (r *Round) deadline() *time.Time {
	if r == nil {
		return nil
	}
	v := reflect.ValueOf(r).Elem()
	f := v.FieldByName("Deadline")
	if !f.IsValid() || !f.CanInterface() {
		return nil
	}
	switch f.Kind() {
	case reflect.Ptr:
		if f.IsNil() {
			return nil
		}
		if t, ok := f.Interface().(*time.Time); ok && t != nil {
			return t
		}
	case reflect.Struct:
		if t, ok := f.Interface().(time.Time); ok {
			return &t
		}
	}
	return nil
}

func (r *Round) DeadlineExceeded(now time.Time) bool {
	d := r.deadline()
	if d == nil || now.IsZero() {
		return false
	}
	return now.After(*d)
}

func (r *Round) RemainingTime(now time.Time) time.Duration {
	d := r.deadline()
	if d == nil {
		return 0
	}
	diff := d.Sub(now)
	if diff < 0 {
		return 0
	}
	return diff
}

func (r *Round) ValidateDecisionTime(now time.Time) error {
	if r.DeadlineExceeded(now) {
		return ErrDecisionAfterDeadline
	}
	return nil
}
