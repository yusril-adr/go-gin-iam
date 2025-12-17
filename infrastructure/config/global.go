package config

import (
	"movies-api-go/constants"
	"movies-api-go/infrastructure/utils"
)

var (
	PORT    = utils.GetEnv("PORT", "3000")
	APP_ENV = utils.GetEnv("APP_ENV", constants.APP_ENV_DEV)
)
