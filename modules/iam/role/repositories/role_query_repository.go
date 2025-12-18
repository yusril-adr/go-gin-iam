package repositories

import (
	"errors"
	mainDb "movies-api-go/infrastructure/databases/main_db"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func FindManyByIds(ids []uuid.UUID) []iamModel.Role {
	var roles []iamModel.Role

	res := mainDb.Connection.Where("id IN ?", ids).Find(&roles)

	err := res.Error
	if err != nil {

		// Check if record not found
		// Then return nil
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []iamModel.Role{}
		}

		panic(err)
	}

	return roles
}
