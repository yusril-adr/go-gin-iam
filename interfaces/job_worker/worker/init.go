package worker

import (
	"fmt"
	"strconv"

	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"

	"movies-api-go/infrastructure/config"
	authWorker "movies-api-go/interfaces/job_worker/modules/iam/auth"
	authJobs "movies-api-go/modules/iam/auth/jobs"
)

func StartListen() {
	redisClientDbConfig, err := strconv.Atoi(config.REDIS_DB)
	if err != nil {
		panic(err.Error())
	}
	schedulerConcurrentConfig, err := strconv.Atoi(config.SCHEDULER_CONCURRENCY)
	if err != nil {
		panic(err.Error())
	}

	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr: fmt.Sprintf("%s:%s", config.REDIS_HOST, config.REDIS_PORT),
			// Omit if no password is required
			Password: config.REDIS_PASSWORD,
			// Use a dedicated db number for asynq.
			// By default, Redis offers 16 databases (0..15)
			DB: redisClientDbConfig,
		},
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: schedulerConcurrentConfig,
			// Optionally specify multiple queues with different priority.
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			// See the godoc for other configuration options
		},
	)

	// mux maps a type to a handler
	mux := asynq.NewServeMux()
	mux.HandleFunc(authJobs.TypeClearExpiredToken, authWorker.ClearExpiredTokenHandler)

	logrus.Info("Scheduler Worker server running ...")

	if err := srv.Run(mux); err != nil {
		panic(fmt.Sprintf("could not run server: %v", err))
	}
}
