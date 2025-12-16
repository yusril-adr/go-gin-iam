package iam

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	mainDb "movies-api-go/infrastructure/databases/main_db"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/models/main_db/iam"
)

/*
- Read json from file
- Find non existing data
- Insert non existing data
*/
func PermissionSeeder() {
	path := filepath.Join("seeders", "main_db", "permissions.json")

	file, err := os.ReadFile(path)
	if err != nil {
		panic(err.Error())
	}

	var permissions []iam.Permission
	if err := json.Unmarshal(file, &permissions); err != nil {
		panic(err.Error())
	}

	jsonPermissionKey := utils.Map(permissions, func(permission iam.Permission) string { return permission.Key })

	mainDb.InitConnection()

	var existingPermissions []iam.Permission
	mainDb.Connection.Where("key In ?", jsonPermissionKey).Find(&existingPermissions)

	nonExistingPermissions := utils.Filter(permissions, func(permission iam.Permission) bool {
		_, isPermissionFound := utils.Find(existingPermissions, func(p iam.Permission) bool { return p.Key == permission.Key })
		return !isPermissionFound
	})

	if len(nonExistingPermissions) > 0 {
		mainDb.Connection.Create(&nonExistingPermissions)
	}

	log.Println("Permissions seeded successfully")
}
