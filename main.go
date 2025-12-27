package main

import (
	"github.com/robfig/cron/v3"

	"movies-api-go/infrastructure/databases/maindb"
	asyncqintegration "movies-api-go/infrastructure/integrations/asyncq"
	"movies-api-go/interfaces/http"
	authJobs "movies-api-go/modules/iam/auth/jobs"
)

func main() {
	maindb.InitConnection()

	asyncqintegration.InitClient()

	initScheduler()

	http.StartListen()
}

func initScheduler() {
	scheduler := cron.New()

	scheduler.AddFunc("0 0 * * *", authJobs.ClearExpiredToken)

	scheduler.Start()
}
