package repositories

import (
	"errors"

	mainDb "movies-api-go/infrastructure/databases/maindb"
	iamModel "movies-api-go/models/main_db/iam"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func FindManyByIds(ids []uuid.UUID) []iamModel.Permission {
	var permissions []iamModel.Permission

	res := mainDb.Connection.Where("id IN ?", ids).Find(&permissions)

	err := res.Error
	if err != nil {

		// Check if record not found
		// Then return nil
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []iamModel.Permission{}
		}

		panic(err)
	}

	return permissions
}
