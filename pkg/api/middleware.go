package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sterrlia/shop-api-go/pkg/config"
)

func AddMiddleware(r *gin.Engine) {
	cfg := config.Get()

	r.Use(ApiKeyAuth(cfg.ApiKey))
}

func ApiKeyAuth(validApiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("key")
		if apiKey != validApiKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			return
		}

		c.Next()
	}
}
