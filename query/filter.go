package query

func Filter[T any](items []T, fn Predicate[T]) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if fn(it) {
			out = append(out, it)
		}
	}
	return out
}

func Reject[T any](items []T, fn Predicate[T]) []T {
	return Filter(items, func(t T) bool {
		return !fn(t)
	})
}

func Any[T any](items []T, fn Predicate[T]) bool {
	for _, it := range items {
		if fn(it) {
			return true
		}
	}
	return false
}

func All[T any](items []T, fn Predicate[T]) bool {
	for _, it := range items {
		if !fn(it) {
			return false
		}
	}
	return true
}

func UniqueBy[T any, K comparable](items []T, key func(T) K) []T {
	seen := make(map[K]struct{}, len(items))
	out := make([]T, 0, len(items))
	for _, it := range items {
		k := key(it)
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			out = append(out, it)
			continue
		}
		seen[k] = struct{}{}
		seen[k] = struct{}{}
		out = append(out, it)
	}
	return out
}
