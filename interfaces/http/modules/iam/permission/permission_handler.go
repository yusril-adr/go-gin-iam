package permission

import (
	"net/http"

	"movies-api-go/constants"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/modules/iam/permission/dtos/params"
	permissionService "movies-api-go/modules/iam/permission/services"

	"github.com/gin-gonic/gin"
)

func CreateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.PermissionCreate)

	result := permissionService.CreatePermission(dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func PaginateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.PermissionPagination)

	result := permissionService.PaginatePermissions(dto)

	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func GetByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	result := permissionService.GetPermissionById(id)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func UpdateByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.PermissionUpdate)

	result := permissionService.UpdatePermission(id, dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func DeleteByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	permissionService.DeletePermission(id)

	ctx.JSON(http.StatusOK, utils.SuccessResult(nil))
}
