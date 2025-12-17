package results

import "github.com/google/uuid"

type RoleResult struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Key  string    `json:"key"`
}
