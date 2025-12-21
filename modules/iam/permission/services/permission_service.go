package services

import (
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"
	"movies-api-go/modules/iam/permission/messages"
	permissionRepository "movies-api-go/modules/iam/permission/repositories"

	"github.com/google/uuid"
)

func FindAndValidateExistingPermissionIds(permissionIds []uuid.UUID) []iamModel.Permission {
	permissions := permissionRepository.FindManyByIds(permissionIds)

	notFoundPermissionIds := utils.Filter(permissionIds, func(permissionId uuid.UUID) bool {
		_, isPermissionFound := utils.Find(permissions, func(permission iamModel.Permission) bool {
			return permission.Id == permissionId
		})
		return !isPermissionFound
	})

	if len(notFoundPermissionIds) > 0 {
		panic(errors.NotFound(messages.ErrPermissionsNotFound(notFoundPermissionIds)))
	}

	return permissions
}
