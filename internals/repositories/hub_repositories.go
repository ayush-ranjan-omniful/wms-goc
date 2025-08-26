package repositories

import (
	"wms-goc/internals/models"

	"gorm.io/gorm"
)

type HubRepository struct {
	db *gorm.DB
}

func NewHubRepository(db *gorm.DB) *HubRepository {
	return &HubRepository{db: db}
}

func (r *HubRepository) Create(hub *models.Hub) error {
	return r.db.Create(hub).Error
}

func (r *HubRepository) GetByID(id uint) (*models.Hub, error) {
	var hub models.Hub
	err := r.db.First(&hub, id).Error
	return &hub, err
}

func (r *HubRepository) GetAll() ([]models.Hub, error) {
	var hubs []models.Hub
	err := r.db.Find(&hubs).Error
	return hubs, err
}
