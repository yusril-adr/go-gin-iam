package main

import (
	"flag"
	"fmt"
	"strings"

	seeder "movies-api-go/cli/seeder/handlers/main_db/iam"
	"movies-api-go/cli/seeder/helpers"
	"movies-api-go/constants"
	mainDb "movies-api-go/infrastructure/databases/main_db"
)

func main() {
	// flags
	dbFlag := flag.String("db", constants.DB_LIST_MAIN, "database to use (main_db, oracle_db, etc)")
	flag.Parse()

	// module argument (positional)
	var module string
	if flag.NArg() > 0 {
		module = flag.Arg(0)
	}

	if *dbFlag == "" {
		*dbFlag = constants.DB_LIST_MAIN
	}

	// seeder registry
	seeders := map[string]helpers.SeederFunc{
		"user":            seeder.UserSeeder,
		"role":            seeder.RoleSeeder,
		"permission":      seeder.PermissionSeeder,
		"role_permission": seeder.RolePermissionSeeder,
		"user_role":       seeder.UserRoleSeeder,
	}

	// db initializer registry
	dbInitializers := map[string]func(){
		constants.DB_LIST_MAIN: mainDb.InitConnection,
	}

	initDb, ok := dbInitializers[strings.ToLower(*dbFlag)]
	if !ok {
		panic(fmt.Errorf("unknown database: %s", *dbFlag))
	}

	// init selected database
	fmt.Println("Using database:", *dbFlag)
	initDb()

	// run single seeder
	if module != "" {
		seederFunc, ok := seeders[strings.ToLower(module)]
		if !ok {
			panic(fmt.Errorf("unknown seeder module: %s", module))
		}

		fmt.Println("Running seeder:", module)
		seederFunc()
		return
	}

	// run all seeders
	fmt.Println("Running ALL seeders")
	for name, seederFunc := range seeders {
		fmt.Println("==============")
		fmt.Println("Running seeder:", name)
		fmt.Println("==============")
		seederFunc()
	}
}
