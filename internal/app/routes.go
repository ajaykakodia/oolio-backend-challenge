package app

import (
	"github.com/ajaykakodia/oolio-backend-challenge/internal/handler"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all routes for the application
func SetupRoutes(router *gin.Engine, ph *handler.ProductHandler, oh *handler.OrderHandler, apiKey string) {
	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Product routes (no auth required)
		api.GET("/product", ph.GetProducts)
		api.GET("/product/:productId", ph.GetProductByID)

		// Order routes (auth required)
		order := api.Group("/order")
		order.Use(middleware.APIKeyAuth(apiKey))
		{
			order.POST("", oh.PlaceOrder)
		}
	}
}
