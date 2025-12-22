package repositories

import (
	"movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/infrastructure/utils"
	iamModel "movies-api-go/models/maindb/iam"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Create(userToken *iamModel.UserToken, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, maindb.Connection)
	res := connection.Create(&userToken)

	err := res.Error
	if err != nil {
		panic(err)
	}
}

func DeleteTokenWithUserId(token string, userId uuid.UUID, transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, maindb.Connection)
	res := connection.
		Where("user_id = ? AND token = ?", userId, token).
		Delete(&iamModel.UserToken{})

	err := res.Error
	if err != nil {
		panic(err)
	}
}

func DeleteExpiredTokens(transaction *gorm.DB) {
	connection := utils.If(transaction != nil, transaction, maindb.Connection)

	res := connection.
		Unscoped().
		Where("expires_at <= ?", time.Now()).
		Delete(&iamModel.UserToken{})

	err := res.Error
	if err != nil {
		panic(err)
	}
}
