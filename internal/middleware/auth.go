package middleware

import (
	"net/http"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
	"github.com/gin-gonic/gin"
)

// APIKeyAuth returns a middleware that validates the API key
func APIKeyAuth(validAPIKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("api_key")

		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ApiResponse{
				Code:    http.StatusUnauthorized,
				Message: "API key is required",
				Type:    "error",
			})
			return
		}

		if apiKey != validAPIKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ApiResponse{
				Code:    http.StatusUnauthorized,
				Message: "Invalid API key",
				Type:    "error",
			})
			return
		}

		c.Next()
	}
}
