package main

import (
	mainDb "movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/interfaces/http"
)

func main() {
	mainDb.InitConnection()

	http.StartListen()
}
