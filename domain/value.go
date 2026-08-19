package domain

import "time"

type Entity struct {
	ID        string
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Page struct {
	Limit  int
	Offset int
}

func (p Page) Normalize(defaultLimit int) Page {
	if p.Limit <= 0 {
		p.Limit = defaultLimit
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	return p
}

type Summary struct {
	Title       string
	Description string
}

func (s Summary) Valid() bool { return s.Title != "" }

func (s Summary) Clone() Summary { return s }
