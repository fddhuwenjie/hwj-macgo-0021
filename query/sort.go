package query

import (
	"sort"
	"time"
)

func StableSort[T any](items []T, key func(T) string, id func(T) string, dir SortDirection) []T {
	out := append([]T(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		ki, kj := key(out[i]), key(out[j])
		if ki == kj {
			return id(out[i]) < id(out[j])
		}
		if dir == SortDesc {
			return ki > kj
		}
		return ki < kj
	})
	return out
}

func StableSortByTime[T any](items []T, when func(T) time.Time, id func(T) string, dir SortDirection) []T {
	out := append([]T(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		ti, tj := when(out[i]), when(out[j])
		if ti.Equal(tj) {
			return id(out[i]) < id(out[j])
		}
		if dir == SortDesc {
			return ti.After(tj)
		}
		return ti.Before(tj)
	})
	return out
}

func SortIntsStable(items []int, dir SortDirection) []int {
	out := append([]int(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if dir == SortDesc {
			return out[i] > out[j]
		}
		return out[i] < out[j]
	})
	return out
}
