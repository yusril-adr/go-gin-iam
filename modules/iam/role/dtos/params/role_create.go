package params

import "github.com/google/uuid"

type RoleCreate struct {
	Name          string      `json:"name" binding:"required"`
	PermissionIds []uuid.UUID `json:"permission_ids" binding:"min=1,dive,uuid"`
}
