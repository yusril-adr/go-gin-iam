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
func RoleSeeder() {
	path := filepath.Join("seeders", "main_db", "roles.json")

	file, err := os.ReadFile(path)
	if err != nil {
		panic(err.Error())
	}

	var roles []iam.Role
	if err := json.Unmarshal(file, &roles); err != nil {
		panic(err.Error())
	}

	jsonRoleKey := utils.Map(roles, func(role iam.Role) string { return role.Key })

	mainDb.InitConnection()

	var existingRoles []iam.Role
	mainDb.Connection.Where("key In ?", jsonRoleKey).Find(&existingRoles)

	nonExistingRoles := utils.Filter(roles, func(role iam.Role) bool {
		_, isRoleFound := utils.Find(existingRoles, func(r iam.Role) bool { return r.Key == role.Key })
		return !isRoleFound
	})

	if len(nonExistingRoles) > 0 {
		mainDb.Connection.Create(&nonExistingRoles)
	}

	log.Println("Roles seeded successfully")
}
