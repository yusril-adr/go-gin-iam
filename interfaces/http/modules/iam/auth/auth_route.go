package auth

import (
	"movies-api-go/interfaces/http/middlewares"
	"movies-api-go/modules/iam/auth/dtos/params"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router gin.IRouter) {
	rg := router.Group("api/v1/iam/auth")

	rg.POST("/sign-in", middlewares.ValidateDto[params.AuthSignInParam](), SignInHandler)
	rg.GET("/profile", middlewares.BearerAccessTokenAuth(), ProfileHandler)
	rg.GET("/renew-token", middlewares.BearerRefreshTokenAuth(), RenewTokenHandler)
	rg.POST("/sign-out", middlewares.BearerRefreshTokenAuth(), SignOutHandler)
}
