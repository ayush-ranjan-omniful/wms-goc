package models

import "time"

type Hub struct {
	ID       uint   `db:"id" json:"id"`
	TenantID string `db:"tenant_id" json:"tenant_id"`
	Name     string `db:"name" json:"name"`
	Address  string `db:"address" json:"address"`
}

type SKU struct {
	ID       uint   `db:"id" json:"id"`
	TenantID string `db:"tenant_id" json:"tenant_id"`
	SellerID string `db:"seller_id" json:"seller_id"`
	SKUCode  string `db:"sku_code" json:"sku_code"`
	Name     string `db:"name" json:"name"`
}

type Inventory struct {
	ID        uint      `db:"id" json:"id"`
	SellerID  string    `db:"seller_id" json:"seller_id"`
	TenantID  string    `db:"tenant_id" json:"tenant_id"`
	SKUCode   string    `db:"sku_code" json:"sku_code"`
	HubID     uint      `db:"hub_id" json:"hub_id"`
	Quantity  int       `db:"quantity" json:"quantity"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// API request structs

type CreateHubRequest struct {
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
}

type CreateSKURequest struct {
	TenantID string `json:"tenant_id"`
	SellerID string `json:"seller_id"`
	SKUCode  string `json:"sku_code"`
	Name     string `json:"name"`
}

type UpdateInventoryRequest struct {
	TenantID string `json:"tenant_id"`
	SellerID string `json:"seller_id"`
	HubID    uint   `json:"hub_id"`
	SKUCode  string `json:"sku_code"`
	Quantity int    `json:"quantity"`
}
