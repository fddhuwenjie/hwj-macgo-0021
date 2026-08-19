package clockidcodec

import (
	"fmt"
	"regexp"
	"time"
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9]+_[A-Za-z0-9]+$`)

func ValidateID(s string) error {
	if !idPattern.MatchString(s) {
		return fmt.Errorf("invalid id: %s", s)
	}
	return nil
}

func ValidateTimeWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("zero time window")
	}
	if start.After(end) {
		return fmt.Errorf("start after end")
	}
	return nil
}

func RequireClock(c Clock) error {
	if c == nil {
		return fmt.Errorf("clock is nil")
	}
	return nil
}
