package utils

import "math"

type Pagination struct {
	Page       int
	PerPage    int
	Total      int
	TotalPages int
	Offset     int
	HasNext    bool
	HasPrev    bool
}

func NewPagination(page, perPage, total int) *Pagination {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	if totalPages < 1 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	offset := (page - 1) * perPage
	if offset < 0 {
		offset = 0
	}

	return &Pagination{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		Offset:     offset,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

func (p *Pagination) NextPage() int {
	if p.HasNext {
		return p.Page + 1
	}
	return p.Page
}

func (p *Pagination) PrevPage() int {
	if p.HasPrev {
		return p.Page - 1
	}
	return p.Page
}
