package repositories

import (
	mainDb "movies-api-go/infrastructure/databases/main_db"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Create(userToken *iamModel.UserToken, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)
	res := connection.Create(&userToken)

	err := res.Error
	if err != nil {
		panic(err)
	}
}

func DeleteByUserIdAndToken(userId uuid.UUID, token string, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, mainDb.Connection)
	res := connection.
		Where("user_id = ? AND token = ?", userId, token).
		Delete(&iamModel.UserToken{})

	err := res.Error
	if err != nil {
		panic(err)
	}
}
