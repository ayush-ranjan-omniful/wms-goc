package repositories

import (
	"wms-goc/internals/models"

	"gorm.io/gorm"
)

type SKURepository struct {
	db *gorm.DB
}

func NewSKURepository(db *gorm.DB) *SKURepository {
	return &SKURepository{db: db}
}

func (r *SKURepository) Create(sku *models.SKU) error {
	return r.db.Create(sku).Error
}

func (r *SKURepository) GetByCodes(tenantID, sellerID string, skuCodes []string) ([]models.SKU, error) {
	var skus []models.SKU
	err := r.db.Where("tenant_id = ? AND seller_id = ? AND sku_code IN ?", tenantID, sellerID, skuCodes).Find(&skus).Error
	return skus, err
}
