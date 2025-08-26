package handlers

import (
	"wms-goc/internals/models"
	"wms-goc/internals/repositories"
	"wms-goc/utils/db"

	"github.com/gin-gonic/gin"
)

func CreateSKU(c *gin.Context) {
	skuRepo := repositories.NewSKURepository(db.GetDB())

	var sku models.SKU
	if err := c.ShouldBindJSON(&sku); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	if err := skuRepo.Create(&sku); err != nil {
		c.JSON(500, gin.H{"error": "Failed to create SKU"})
		return
	}

	c.JSON(201, gin.H{"data": sku})
}

func GetSKUs(c *gin.Context) {
	skuRepo := repositories.NewSKURepository(db.GetDB())

	tenantID := c.Query("tenant_id")
	sellerID := c.Query("seller_id")
	skuCodes := c.QueryArray("sku_codes")

	skus, err := skuRepo.GetByCodes(tenantID, sellerID, skuCodes)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve SKUs"})
		return
	}

	c.JSON(200, gin.H{"data": skus})
}
