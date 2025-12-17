package repositories

import (
	mainDb "movies-api-go/infrastructure/databases/main_db"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/google/uuid"
)

func SaveUserToken(userToken *iamModel.UserToken) {
	res := mainDb.Connection.Create(&userToken)

	err := res.Error
	if err != nil {
		panic(err)
	}
}

func DeleteUserToken(userId uuid.UUID, token string) {
	res := mainDb.Connection.Delete(&iamModel.UserToken{
		UserId: userId,
		Token:  token,
	})

	err := res.Error
	if err != nil {
		panic(err)
	}
}
