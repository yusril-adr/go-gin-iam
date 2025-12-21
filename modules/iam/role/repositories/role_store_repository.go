package repositories

import (
	mainDb "movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func Create(role *iamModel.Role, transaction *gorm.DB) *iamModel.Role {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Create(&role)

	err := res.Error
	if err != nil {
		panic(err)
	}

	return role
}

func Update(role *iamModel.Role, transaction *gorm.DB) *iamModel.Role {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	// Clear relations
	role.Permissions = nil

	res := connection.Save(&role)
	err := res.Error
	if err != nil {
		panic(err)
	}

	return role
}

func UpdateRolePermission(role *iamModel.Role, permissions []iamModel.Permission, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)
	utils.LogJson(role, logrus.InfoLevel)
	utils.LogJson(permissions, logrus.InfoLevel)

	// Clear relations
	connection.Model(role).Association("Permissions").Clear()
	err := connection.Model(role).Association("Permissions").Replace(permissions)
	if err != nil {
		panic(err)
	}
}

func Delete(role *iamModel.Role, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Delete(&role)

	err := res.Error
	if err != nil {
		panic(err)
	}
}
