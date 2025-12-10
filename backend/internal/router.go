package internal

import (
	"service-exchange/internal/blockchain"

	"github.com/gin-gonic/gin"
)

func NewRouter(bc *blockchain.Client) *gin.Engine {
	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Private-Key")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	serviceHandler := NewServiceHandler(bc)

	api := r.Group("/api")
	{
		api.POST("/register", serviceHandler.Register)
		api.POST("/login", serviceHandler.Login)
		api.POST("/logout", serviceHandler.Logout)
		api.GET("/status", serviceHandler.GetStatus)
		api.POST("/services", serviceHandler.PostService)
		api.GET("/services/available", serviceHandler.GetAvailableServices)
		api.GET("/services/my", serviceHandler.GetMyServices)
		api.GET("/services/orders", serviceHandler.GetMyOrders)
		api.POST("/services/:id/order", serviceHandler.StartOrder)
		api.POST("/services/:id/complete", serviceHandler.CompleteWork)
		api.POST("/services/:id/pay", serviceHandler.ConfirmAndPay)
		api.POST("/tokens/give", serviceHandler.GiveTokens)
	}

	return r
}

