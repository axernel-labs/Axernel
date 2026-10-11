package stores

const (
	DefaultPageSize = 30
	MaxPageSize     = 100
)

type ListParams struct {
	Page     int
	PageSize int
}

func (p ListParams) Normalize() ListParams {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = DefaultPageSize
	}
	if p.PageSize > MaxPageSize {
		p.PageSize = MaxPageSize
	}
	return p
}

func (p ListParams) Limit() int {
	return p.Normalize().PageSize
}

func (p ListParams) Offset() int {
	p = p.Normalize()
	return (p.Page - 1) * p.PageSize
}

func (p ListParams) TotalPages(total int64) int {
	limit := int64(p.Limit())
	pages := total / limit
	if total%limit != 0 {
		pages++
	}
	return int(pages)
}

type PaginatedResult[T any] struct {
	Items      []T
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}
