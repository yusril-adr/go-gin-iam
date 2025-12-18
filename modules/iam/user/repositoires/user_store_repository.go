package repositories

import (
	mainDb "movies-api-go/infrastructure/databases/main_db"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"

	"gorm.io/gorm"
)

func Create(user *iamModel.User, transaction *gorm.DB) *iamModel.User {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Create(&user)

	err := res.Error
	if err != nil {
		panic(err)
	}

	return user
}

func Update(user *iamModel.User, transaction *gorm.DB) *iamModel.User {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	// Clear relations
	user.Roles = nil

	res := connection.Save(&user)
	err := res.Error
	if err != nil {
		panic(err)
	}

	return user
}

func UpdateUserRole(user *iamModel.User, roles []iamModel.Role, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	// Clear relations
	connection.Model(user).Association("Roles").Clear()
	err := connection.Model(user).Association("Roles").Replace(roles)
	if err != nil {
		panic(err)
	}
}

func Delete(user *iamModel.User, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Delete(&user)

	err := res.Error
	if err != nil {
		panic(err)
	}
}
