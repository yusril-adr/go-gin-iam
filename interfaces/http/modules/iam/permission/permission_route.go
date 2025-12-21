package permission

import (
	"movies-api-go/interfaces/http/middlewares"
	"movies-api-go/modules/iam/permission/dtos/params"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router gin.IRouter) {
	rg := router.Group("api/v1/iam/permissions")

	rg.Use(
		middlewares.BearerAccessTokenAuth(),
	)

	rg.POST("/", middlewares.ValidateDto[params.PermissionCreate](), CreateHandler)
	rg.GET("/", middlewares.ValidateDto[params.PermissionPagination](), PaginateHandler)
	rg.GET("/:id", GetByIdHandler)
	rg.PUT("/:id", middlewares.ValidateDto[params.PermissionUpdate](), UpdateByIdHandler)
	rg.DELETE("/:id", DeleteByIdHandler)
}
