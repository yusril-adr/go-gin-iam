package params

import (
	"movies-api-go/infrastructure/dtos/params"
)

type PermissionPagination struct {
	params.Pagination
}

func (p *PermissionPagination) SetDefaultValue() {
	p.Pagination.SetDefaultValue()
}
