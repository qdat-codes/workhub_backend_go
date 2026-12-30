package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/qdat-codes/go-service/internal/delivery/http/handler"
	"github.com/qdat-codes/go-service/internal/delivery/http/middleware"
)

func NewRouter(router *gin.Engine) *gin.Engine {
	router = gin.New()

	// Register global middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// initialize handlers
	healthHandler := handler.NewHealthHandler()

	// heath check
	router.GET("/health", healthHandler.Check)

	// API version 1
	api := router.Group("/api/v1")
	{
		api.GET("/health", healthHandler.Check)
	}

	// apply api key middleware
	protected := router.Group("/api/v1/protected")
	protected.Use(middleware.ApiKeyMiddleware())
	{
		protected.GET("/profile", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "Access granted"})
		})
	}

	return router
}
