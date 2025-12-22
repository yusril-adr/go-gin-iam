package main

import (
	maindb "movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/interfaces/job_worker/worker"
)

func main() {
	maindb.InitConnection()

	worker.StartListen()
}
