package params

type PermissionCreate struct {
	Name string `json:"name" binding:"required"`
}
