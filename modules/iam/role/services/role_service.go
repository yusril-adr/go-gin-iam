package services

import (
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"
	"movies-api-go/modules/iam/role/messages"
	roleRepository "movies-api-go/modules/iam/role/repositories"

	"github.com/google/uuid"
)

func FindAndValidateExistingRoleIds(roleIds []uuid.UUID) []iamModel.Role {
	roles := roleRepository.FindManyByIds(roleIds)

	notFoundRoleIds := utils.Filter(roleIds, func(roleId uuid.UUID) bool {
		_, isRoleFound := utils.Find(roles, func(role iamModel.Role) bool { return role.Id == roleId })
		return !isRoleFound
	})

	if len(notFoundRoleIds) > 0 {
		panic(errors.NotFound(messages.ErrRolesNotFound(notFoundRoleIds)))
	}

	return roles
}
