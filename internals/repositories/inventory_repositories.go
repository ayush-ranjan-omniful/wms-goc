package repositories

import (
	"wms-goc/internals/models"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) Create(inventory *models.Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *InventoryRepository) Upsert(inventory *models.Inventory) error {
	return r.db.Save(inventory).Error
}

func (r *InventoryRepository) GetByHubAndSeller(hubID uint, sellerID string) ([]models.Inventory, error) {
	var inventory []models.Inventory
	err := r.db.Where("hud_id = ? AND seller_id = ?", hubID, sellerID).Find(&inventory).Error
	return inventory, err
}

func (r *InventoryRepository) UpdateQuantity(hubID uint, sellerID string, skuCode string, quantity int) error {
	return r.db.Model(&models.Inventory{}).
		Where("hub_id = ? AND seller_id = ? AND sku_code = ?", hubID, sellerID, skuCode).
		Update("quantity", gorm.Expr("quantity - ?", quantity)).Error
}
