package jobs

import (
	"fmt"
	"movies-api-go/infrastructure/config"
	"strconv"

	"github.com/hibiken/asynq"
)

var (
	Client *asynq.Client
)

func InitClient() {
	redisClientDbConfig, err := strconv.Atoi(config.REDIS_DB)
	if err != nil {
		panic(err.Error())
	}

	Client = asynq.NewClient(asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%s", config.REDIS_HOST, config.REDIS_PORT),
		// Omit if no password is required
		Password: config.REDIS_PASSWORD,
		// Use a dedicated db number for asynq.
		// By default, Redis offers 16 databases (0..15)
		DB: redisClientDbConfig,
	})
}
