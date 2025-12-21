package params

import (
	"movies-api-go/infrastructure/dtos/params"

	"github.com/google/uuid"
)

type UserPagination struct {
	params.Pagination
	RoleIds *[]uuid.UUID `form:"role_ids" binding:"omitempty,dive,uuid"`
}

func (p *UserPagination) SetDefaultValue() {
	p.Pagination.SetDefaultValue()

	if p.RoleIds == nil {
		p.RoleIds = &[]uuid.UUID{}
	}
}
