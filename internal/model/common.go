package model

// PageParams are the validated pagination inputs (?page=2&limit=20).
type PageParams struct {
	Page  int
	Limit int
}

func (p PageParams) Offset() int { return (p.Page - 1) * p.Limit }

// PageResult is the envelope returned by every list endpoint.
type PageResult[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// NewPageResult builds the envelope and guarantees "data" is [] not null.
func NewPageResult[T any](data []T, p PageParams, total int) PageResult[T] {
	if data == nil {
		data = []T{}
	}
	pages := 0
	if total > 0 {
		pages = (total + p.Limit - 1) / p.Limit
	}
	return PageResult[T]{Data: data, Page: p.Page, Limit: p.Limit, Total: total, TotalPages: pages}
}
