package main

import (
	"github.com/robfig/cron/v3"

	"movies-api-go/infrastructure/databases/maindb"
	"movies-api-go/infrastructure/jobs"
	"movies-api-go/interfaces/http"
	authJobs "movies-api-go/modules/iam/auth/jobs"
)

func main() {
	maindb.InitConnection()

	jobs.InitClient()

	initScheduler()

	http.StartListen()
}

func initScheduler() {
	scheduler := cron.New()

	scheduler.AddFunc("0 0 * * *", authJobs.ClearExpiredToken)
	scheduler.AddFunc("* * * * *", authJobs.ClearExpiredToken)
	scheduler.AddFunc("* * * * *", authJobs.ClearExpiredToken)
	scheduler.AddFunc("* * * * *", authJobs.ClearExpiredToken)
	scheduler.AddFunc("* * * * *", authJobs.ClearExpiredToken)
	scheduler.AddFunc("* * * * *", authJobs.ClearExpiredToken)

	scheduler.Start()
}
