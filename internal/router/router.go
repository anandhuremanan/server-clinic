// internal/router/router.go
package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/anandhuremanan/clinicserver/internal/handlers"
)

func Setup() *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(cors.Default())

	r.GET("/health", handlers.Health)

	api := r.Group("/api/v1")
	{
		api.GET("/users", handlers.GetUsers)
	}

	return r
}
