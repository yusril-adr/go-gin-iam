package config

import (
	"movies-api-go/infrastructure/utils"
)

var (
	SCHEDULER_CONCURRENCY = utils.GetEnv("SCHEDULER_CONCURRENCY", "10")
)
