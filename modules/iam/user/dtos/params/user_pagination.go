package params

import (
	"movies-api-go/infrastructure/dtos/params"
)

type UserPagination struct {
	params.Pagination
	RoleIds *[]string `form:"role_ids" binding:"omitempty,dive,uuid"`
}

func (p *UserPagination) SetDefaultValue() {
	p.Pagination.SetDefaultValue()

	if p.RoleIds == nil {
		p.RoleIds = &[]string{}
	}
}
