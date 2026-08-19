package query

import "time"

type SortDirection int

const (
	SortAsc SortDirection = iota
	SortDesc
)

type Predicate[T any] func(T) bool

type Page struct {
	Number   int `json:"number"`
	Size     int `json:"size"`
	Total    int `json:"total"`
	Returned int `json:"returned"`
}

type Paged[T any] struct {
	Items []T  `json:"items"`
	Page  Page `json:"page"`
}

type DiffEntry struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Left   string `json:"left,omitempty"`
	Right  string `json:"right,omitempty"`
}

type DiffResult struct {
	Entries []DiffEntry `json:"entries"`
}

type Entity interface {
	GetID() string
	GetCreatedAt() time.Time
}
