package repositories

import (
	mainDb "movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"

	"gorm.io/gorm"
)

func Create(permission *iamModel.Permission, transaction *gorm.DB) *iamModel.Permission {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Create(&permission)

	err := res.Error
	if err != nil {
		panic(err)
	}

	return permission
}

func Update(permission *iamModel.Permission, transaction *gorm.DB) *iamModel.Permission {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Save(&permission)
	err := res.Error
	if err != nil {
		panic(err)
	}

	return permission
}

func Delete(permission *iamModel.Permission, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)

	res := connection.Delete(&permission)

	err := res.Error
	if err != nil {
		panic(err)
	}
}
