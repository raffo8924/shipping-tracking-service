package common

import "math"

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 100
)

type Pagination struct {
	Page   int
	Limit  int
	Offset int
}

func BuildPagination(page *int, limit *int) Pagination {
	p := DefaultPage
	if page != nil && *page > 0 {
		p = *page
	}

	l := DefaultLimit
	if limit != nil && *limit > 0 {
		l = *limit
	}

	if l > MaxLimit {
		l = MaxLimit
	}

	offset := (p - 1) * l

	return Pagination{
		Page:   p,
		Limit:  l,
		Offset: offset,
	}
}

func BuildPageInfo(page int, limit int, total int) (hasNext bool, hasPrevious bool) {
	if page > DefaultPage {
		hasPrevious = true
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	hasNext = page < totalPages
	return
}
