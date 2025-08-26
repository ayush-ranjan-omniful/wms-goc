package handlers

import (
	"strconv"
	"wms-goc/internals/models"
	"wms-goc/internals/repositories"
	"wms-goc/utils/db"

	"github.com/gin-gonic/gin"
)

func GetInventory(c *gin.Context) {
	inventoryRepo := repositories.NewInventoryRepository(db.GetDB())

	hubID, _ := strconv.ParseUint(c.Param("hub_id"), 10, 32)
	sellerID := c.Query("seller_id")

	inventory, err := inventoryRepo.GetByHubAndSeller(uint(hubID), sellerID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve inventory"})
		return
	}

	c.JSON(200, gin.H{"data": inventory})
}

func UpdateInventory(c *gin.Context) {
	inventoryRepo := repositories.NewInventoryRepository(db.GetDB())

	var inventory models.Inventory

	if err := c.ShouldBindJSON(&inventory); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	if err := inventoryRepo.Upsert(&inventory); err != nil {
		c.JSON(500, gin.H{"error": "Failed to update inventory"})
		return
	}

	c.JSON(200, gin.H{"data": inventory})
}
