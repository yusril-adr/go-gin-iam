package user

import (
	"movies-api-go/constants"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/modules/iam/user/dtos/params"
	userService "movies-api-go/modules/iam/user/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.UserCreate)

	result := userService.CreateUser(dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func PaginateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.UserPagination)

	result := userService.PaginateUsers(dto)

	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func GetByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	result := userService.GetUserById(id)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func UpdateByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.UserUpdate)

	result := userService.UpdateUser(id, dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func DeleteByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	userService.DeleteUser(id)

	ctx.JSON(http.StatusOK, utils.SuccessResult(nil))
}
