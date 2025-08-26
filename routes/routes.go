package routes

import (
	"wms-goc/handlers"

	"github.com/gin-gonic/gin"
	"github.com/omniful/go_commons/http"
)

func SetupRoutes(Router *http.Server) {
	v1 := Router.Group("/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "WMS service running"})
		})

		// Hub routes
		hubs := v1.Group("/hubs")
		{
			hubs.POST("/", handlers.CreateHub)
			hubs.GET("/:id", handlers.GetHub)
			hubs.GET("/", handlers.GetAllHubs)
		}

		// SKU routes
		skus := v1.Group("/skus")
		{
			skus.POST("/", handlers.CreateSKU)
			skus.GET("/", handlers.GetSKUs)
		}

		// Inventory routes
		inventory := v1.Group("/inventory")
		{
			inventory.GET("/", handlers.GetInventory)
			inventory.PUT("/", handlers.UpdateInventory)
		}
	}
}
