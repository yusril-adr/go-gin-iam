package role

import (
	"iam-service/interfaces/http/middlewares"
	"iam-service/modules/iam/role/dtos/params"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router gin.IRouter) {
	rg := router.Group("api/v1/iam/roles")

	rg.Use(
		middlewares.BearerAccessTokenAuth(),
	)

	rg.POST("/", middlewares.ValidateDto[params.RoleCreate](), CreateHandler)
	rg.GET("/", middlewares.ValidateDto[params.RolePagination](), PaginateHandler)
	rg.GET("/:id", GetByIdHandler)
	rg.PUT("/:id", middlewares.ValidateDto[params.RoleUpdate](), UpdateByIdHandler)
	rg.DELETE("/:id", DeleteByIdHandler)
}
