dev:
	go run main.go

migrate-up:
	go run cli/migrate/main.go up --db=${db}

migrate-down:
	go run cli/migrate/main.go down --db=${db}

migrate-force:
	go run cli/migrate/main.go force "${version}" --db=${db}

seed:
	go run cli/seeder/main.go ${module} --db=${db}
