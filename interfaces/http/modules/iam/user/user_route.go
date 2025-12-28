package user

import (
	"iam-service/interfaces/http/middlewares"
	"iam-service/modules/iam/user/dtos/params"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router gin.IRouter) {
	rg := router.Group("api/v1/iam/users")

	rg.Use(
		middlewares.BearerAccessTokenAuth(),
	)

	rg.POST("/", middlewares.ValidateDto[params.UserCreate](), CreateHandler)
	rg.GET("/", middlewares.ValidateDto[params.UserPagination](), PaginateHandler)
	rg.GET("/:id", GetByIdHandler)
	rg.PUT("/:id", middlewares.ValidateDto[params.UserUpdate](), UpdateByIdHandler)
	rg.DELETE("/:id", DeleteByIdHandler)
}
