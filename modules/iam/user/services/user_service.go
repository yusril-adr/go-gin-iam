package services

import (
	"github.com/google/uuid"

	"movies-api-go/infrastructure/errors"
	iamModel "movies-api-go/models/main_db/iam"
	"movies-api-go/modules/iam/user/messages"
	userRepository "movies-api-go/modules/iam/user/repositoires"
)

func GetUserById(id uuid.UUID) *iamModel.User {
	user := userRepository.FindById(id)

	if user == nil {
		panic(errors.NotFound(messages.ErrUserNotFound))
	}

	return user
}
