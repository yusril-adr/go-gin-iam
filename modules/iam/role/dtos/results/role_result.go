package results

import (
	"github.com/google/uuid"

	iamModel "movies-api-go/models/main_db/iam"
)

type RoleResult struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Key  string    `json:"key"`
}

func (r *RoleResult) MapModel(role iamModel.Role) {
	r.Id = role.Id
	r.Name = role.Name
	r.Key = role.Key
}
