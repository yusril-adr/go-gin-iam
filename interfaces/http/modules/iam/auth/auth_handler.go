package auth

import (
	"movies-api-go/constants"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/modules/iam/auth/dtos/params"
	authService "movies-api-go/modules/iam/auth/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SignInHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.AuthSignInParam)

	result := authService.SignIn(dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func ProfileHandler(ctx *gin.Context) {
	user := ctx.MustGet(constants.CTX_TOKEN_KEY).(string)

	result := authService.Profile(user)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func RenewTokenHandler(ctx *gin.Context) {
	refreshToken := ctx.MustGet(constants.CTX_TOKEN_KEY).(string)

	result := authService.RenewToken(refreshToken)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func SignOutHandler(ctx *gin.Context) {
	refreshToken := ctx.MustGet(constants.CTX_TOKEN_KEY).(string)

	authService.SignOut(refreshToken)

	ctx.JSON(http.StatusOK, utils.SuccessResult(nil))
}
