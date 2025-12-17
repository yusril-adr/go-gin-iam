package results

import (
	"movies-api-go/modules/iam/role/dtos/results"

	"github.com/google/uuid"
)

type UserResult struct {
	Id    uuid.UUID             `json:"id"`
	Name  string                `json:"name"`
	Email string                `json:"email"`
	Roles []*results.RoleResult `json:"roles"`
}
