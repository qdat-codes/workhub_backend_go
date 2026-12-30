package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ApiKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-KEY")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "API key is required"})
			return
		}

		if apiKey != "workhub-secret" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Invalid API key"})
			return
		}

		c.Next()
	}
}
