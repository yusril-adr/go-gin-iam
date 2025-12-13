package config

import (
	"movies-api-go/infrastructure/utils"
)

var (
	PORT = utils.GetEnv("PORT", "3000")
)
