package handlers

import (
	"strconv"
	"wms-goc/internals/models"
	"wms-goc/internals/repositories"
	"wms-goc/utils/db"

	"github.com/gin-gonic/gin"
)

func CreateHub(c *gin.Context) {
	hubRepo := repositories.NewHubRepository(db.GetDB())

	var hub models.Hub
	if err := c.ShouldBindJSON(&hub); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	if err := hubRepo.Create(&hub); err != nil {
		c.JSON(500, gin.H{"error": "Failed to create hub"})
		return
	}

	c.JSON(201, gin.H{"data": hub})
}

func GetHub(c *gin.Context) {
	hubRepo := repositories.NewHubRepository(db.GetDB())

	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	hub, err := hubRepo.GetByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "Hub not found"})
		return
	}

	c.JSON(200, gin.H{"data": hub})
}

func GetAllHubs(c *gin.Context) {
	hubRepo := repositories.NewHubRepository(db.GetDB())

	hubs, err := hubRepo.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve hubs"})
		return
	}

	c.JSON(200, gin.H{"data": hubs})
}
