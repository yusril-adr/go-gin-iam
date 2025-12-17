package main

import (
	mainDb "movies-api-go/infrastructure/databases/main_db"
	"movies-api-go/interfaces/http"
)

func main() {
	mainDb.InitConnection()

	http.StartListen()
}
