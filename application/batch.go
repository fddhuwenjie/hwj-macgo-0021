package application

import "context"

type BatchItem[T any] struct {
	Key   string
	Value T
}

type BatchResult[T any] struct {
	Key     string
	Success bool
	Err     string
	Result  T
}

func ExecuteBatch[T any](ctx context.Context, items []T, key func(T) string, action func(context.Context, T) error) ([]BatchResult[T], error) {
	if ctx == nil {
		ctx = context.Background()
	}
	results := make([]BatchResult[T], 0, len(items))
	for _, item := range items {
		if ctx.Err() != nil {
			results = append(results, BatchResult[T]{Key: key(item), Success: false, Err: ctx.Err().Error(), Result: item})
			return results, ctx.Err()
		}
		err := action(ctx, item)
		if err != nil {
			results = append(results, BatchResult[T]{Key: key(item), Success: false, Err: err.Error(), Result: item})
			continue
		}
		results = append(results, BatchResult[T]{Key: key(item), Success: true, Result: item})
	}
	if ctx.Err() != nil {
		return results, ctx.Err()
	}
	return results, nil
}
