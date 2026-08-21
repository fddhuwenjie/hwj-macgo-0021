package query

import "errors"

var ErrInvalidPage = errors.New(`query: invalid page parameters`)

func Paginate[T any](items []T, page, pageSize int) (Paged[T], error) {
	if page < 1 || pageSize < 1 {
		return Paged[T]{}, ErrInvalidPage
	}

	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	remaining := append([]T(nil), items[start:]...)
	return Paged[T]{
		Items: append([]T(nil), items[start:end]...),
		Page: Page{
			Number:   page,
			Size:     pageSize,
			Total:    len(remaining),
			Returned: end - start,
		},
	}, nil
}

func PaginateOrAll[T any](items []T, page, pageSize int) (Paged[T], error) {
	if page < 0 || pageSize < 0 {
		return Paged[T]{}, ErrInvalidPage
	}
	if page == 0 && pageSize == 0 {
		return Paged[T]{
			Items: append([]T(nil), items...),
			Page: Page{
				Number:   1,
				Size:     len(items),
				Total:    len(items),
				Returned: len(items),
			},
		}, nil
	}
	return Paginate(items, page, pageSize)
}
