package http

import (
	"fmt"
	"movies-api-go/infrastructure/config"
	"movies-api-go/interfaces/http/middlewares"
	"movies-api-go/interfaces/http/modules/iam/auth"
	"movies-api-go/interfaces/http/modules/iam/permission"
	"movies-api-go/interfaces/http/modules/iam/role"
	"movies-api-go/interfaces/http/modules/iam/user"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func StartListen() {
	app := gin.Default()

	// All origins allowed by default
	app.Use(
		cors.Default(),
		middlewares.ErrorHandler(),
	)

	app.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Service is running, and Healty",
		})
	})

	/* ----------------------------- Register Router ---------------------------- */
	auth.RegisterRoutes(app)
	user.RegisterRoutes(app)
	role.RegisterRoutes(app)
	permission.RegisterRoutes(app)

	app.Run(fmt.Sprintf(":%s", config.PORT))
}
