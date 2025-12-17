package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"movies-api-go/constants"
	"movies-api-go/infrastructure/config"
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/types"
	"movies-api-go/infrastructure/utils"
)

func BearerAccessTokenAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			logrus.Warn("Authorization header is empty")
			panic(errors.Unauthorized("UnAuthorized"))
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			logrus.Warn("Invalid Authorization header")
			panic("UnAuthorized")
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			logrus.Warn("Token is empty")
			panic(errors.Unauthorized("UnAuthorized"))
		}

		userPayload := utils.ParseToken[*types.TUserPayload](token, config.JWT_ACCESS_TOKEN_SECRET)

		ctx.Set(constants.CTX_USER_KEY, userPayload)
		ctx.Set(constants.CTX_TOKEN_KEY, token)

		ctx.Next()
	}
}

func BearerRefreshTokenAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			logrus.Warn("Authorization header is empty")
			panic(errors.Unauthorized("UnAuthorized"))
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			logrus.Warn("Invalid Authorization header")
			panic("UnAuthorized")
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			logrus.Warn("Token is empty")
			panic(errors.Unauthorized("UnAuthorized"))
		}

		userPayload := utils.ParseToken[*types.TUserPayload](token, config.JWT_REFRESH_TOKEN_SECRET)

		ctx.Set(constants.CTX_USER_KEY, userPayload)
		ctx.Set(constants.CTX_TOKEN_KEY, token)

		ctx.Next()
	}
}
