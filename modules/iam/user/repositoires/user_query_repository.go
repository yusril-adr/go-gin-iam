package repositories

import (
	"errors"
	mainDb "movies-api-go/infrastructure/databases/main_db"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func FindByEmail(email string) *iamModel.User {
	var user *iamModel.User
	res := mainDb.Connection.Preload("Roles").Where("email = ?", email).First(&user)

	err := res.Error
	if err != nil {

		// Check if record not found
		// Then return nil
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		panic(err)
	}

	return user
}

func FindById(id uuid.UUID) *iamModel.User {
	var user *iamModel.User
	res := mainDb.Connection.Preload("Roles").Where("id = ?", id).First(&user)

	err := res.Error
	if err != nil {

		// Check if record not found
		// Then return nil
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		panic(err)
	}

	return user
}
