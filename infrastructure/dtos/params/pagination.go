package params

import (
	"movies-api-go/constants"
	"movies-api-go/infrastructure/types"
)

type Pagination struct {
	types.TDefaultValueParam
	Page    *int    `form:"page" binding:"omitempty"`
	PerPage *int    `form:"per_page" binding:"omitempty"`
	SortBy  *string `form:"sort_by" binding:"omitempty"`
	Order   *string `form:"order" binding:"omitempty,pagination_order"`
	Search  *string `form:"search" binding:"omitempty"`
}

func (p *Pagination) SetDefaultValue() {
	if p.Page == nil {
		page := 1
		p.Page = &page
	}

	if p.PerPage == nil {
		perPage := 10
		p.PerPage = &perPage
	}

	if p.SortBy == nil {
		sortBy := "updated_at"
		p.SortBy = &sortBy
	}

	if p.Order == nil {
		order := constants.PAGINATION_ORDER_DESC
		p.Order = &order
	}
}
