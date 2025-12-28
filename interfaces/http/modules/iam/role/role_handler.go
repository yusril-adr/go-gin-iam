package role

import (
	"net/http"

	"iam-service/constants"
	"iam-service/infrastructure/utils"
	"iam-service/modules/iam/role/dtos/params"
	roleService "iam-service/modules/iam/role/services"

	"github.com/gin-gonic/gin"
)

func CreateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.RoleCreate)

	result := roleService.CreateRole(dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func PaginateHandler(ctx *gin.Context) {
	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.RolePagination)

	result := roleService.PaginateRoles(dto)

	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func GetByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	result := roleService.GetRoleById(id)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func UpdateByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	dto := ctx.MustGet(constants.CTX_DTO_KEY).(*params.RoleUpdate)

	result := roleService.UpdateRole(id, dto)
	ctx.JSON(http.StatusOK, utils.SuccessResult(result))
}

func DeleteByIdHandler(ctx *gin.Context) {
	paramId := ctx.Param("id")
	id := utils.UUIDChecker(paramId, "id")

	roleService.DeleteRole(id)

	ctx.JSON(http.StatusOK, utils.SuccessResult(nil))
}
