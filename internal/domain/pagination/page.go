package pagination

import "errors"

var ErrPage = errors.New("invalid page")

type Query struct {
	Offset int
	Limit  int
	Sort   string
	Desc   bool
}

func (q Query) Normalize(allowed map[string]bool) (Query, error) {
	if q.Offset < 0 || q.Limit < 0 || q.Limit > 100 {
		return Query{}, ErrPage
	}
	if q.Sort == "" {
		q.Sort = "name"
	}
	if !allowed[q.Sort] {
		return Query{}, ErrPage
	}
	if q.Limit == 0 {
		q.Limit = 20
	}
	return q, nil
}

type Result[T any] struct {
	Items      []T  `json:"items"`
	Offset     int  `json:"offset"`
	Limit      int  `json:"limit"`
	NextOffset *int `json:"next_offset,omitempty"`
}

func Build[T any](items []T, q Query) Result[T] {
	r := Result[T]{Items: items, Offset: q.Offset, Limit: q.Limit}
	next := q.Offset + len(items)
	if len(items) == q.Limit {
		r.NextOffset = &next
	}
	return r
}
