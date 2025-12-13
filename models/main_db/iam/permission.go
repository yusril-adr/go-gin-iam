package iam

import models "movies-api-go/models/main_db"

type Permission struct {
	models.Base
	Name string `gorm:"size:255;not null" json:"name"`
	Key  string `gorm:"size:255;not null" json:"key"`
}
