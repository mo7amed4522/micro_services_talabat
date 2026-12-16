package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type InventoryItem struct {
	ID        string         `gorm:"primaryKey;size:36" json:"id"`
	ProductID string         `gorm:"index;size:36" json:"product_id"`
	VendorID  string         `gorm:"index;size:36" json:"vendor_id"`
	Warehouse string         `gorm:"size:128" json:"warehouse"`
	Quantity  int32          `json:"quantity"`
	Reserved  int32          `json:"reserved"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewInventoryItem(productID, vendorID, warehouse string, quantity int32) *InventoryItem {
	warehouse = strings.TrimSpace(warehouse)
	return &InventoryItem{
		ID:        uuid.NewString(),
		ProductID: productID,
		VendorID:  vendorID,
		Warehouse: warehouse,
		Quantity:  quantity,
		Reserved:  0,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
