package application

import (
	"context"
	"errors"
	"sort"
)

type QueryPage struct {
	Offset int
	Limit  int
}

func ValidatePage(page QueryPage) error {
	if page.Offset < 0 {
		return errors.New("application: invalid offset")
	}
	if page.Limit < 0 {
		return errors.New("application: invalid limit")
	}
	return nil
}

func FilterSlice[T any](ctx context.Context, items []T, predicate func(T) bool) []T {
	if ctx == nil {
		ctx = context.Background()
	}
	filtered := make([]T, 0, len(items))
	for _, item := range items {
		if ctx.Err() != nil {
			break
		}
		if predicate != nil && predicate(item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func StableSort[T any](ctx context.Context, items []T, less func(a, b T) bool) []T {
	if ctx == nil {
		ctx = context.Background()
	}
	sorted := append([]T(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if ctx.Err() != nil || less == nil {
			return false
		}
		return less(sorted[i], sorted[j])
	})
	return sorted
}

func Paginate[T any](ctx context.Context, items []T, page QueryPage) ([]T, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ValidatePage(page); err != nil {
		return nil, err
	}
	if page.Limit == 0 || page.Offset >= len(items) {
		return []T{}, nil
	}
	end := page.Offset + page.Limit
	if end > len(items) {
		end = len(items)
	}
	return append([]T(nil), items[page.Offset:end]...), nil
}
