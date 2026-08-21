package scheduler

import "time"

type BackoffFunc func(attempt int) time.Duration

func ExponentialBackoff(initial time.Duration, max time.Duration) BackoffFunc {
	if initial <= 0 {
		initial = time.Second
	}
	if max <= 0 {
		max = time.Minute
	}

	return func(attempt int) time.Duration {
		if attempt < 1 {
			attempt = 1
		}
		d := initial
		for i := 1; i < attempt; i++ {
			next := d * 2
			if next > max {
				d = next
				break
			}
			d = next
		}
		return d
	}
}

func LinearBackoff(step time.Duration, max time.Duration) BackoffFunc {
	if step <= 0 {
		step = time.Second
	}
	if max <= 0 {
		max = time.Minute
	}

	return func(attempt int) time.Duration {
		if attempt < 1 {
			attempt = 1
		}
		d := step * time.Duration(attempt)
		if d > max {
			return max
		}
		return d
	}
}

func ConstantBackoff(d time.Duration) BackoffFunc {
	if d <= 0 {
		d = time.Second
	}
	return func(attempt int) time.Duration {
		return d
	}
}
