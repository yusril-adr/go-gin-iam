package main

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"movies-api-go/infrastructure/config"
	mainDb "movies-api-go/infrastructure/databases/main_db"
)

func main() {
	mainDb.InitConnection()

	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Service is running, and Healty",
		})
	})

	// All origins allowed by default
	router.Use(cors.Default())
	router.Run(fmt.Sprintf(":%s", config.PORT))
}
