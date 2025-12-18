package params

import "github.com/google/uuid"

type UserCreate struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password"`

	RoleIds []uuid.UUID `json:"role_ids" binding:"min=1,dive,uuid"`
}
