package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Product struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Description string         `gorm:"size:1000" json:"description"`
	CategoryID  string         `gorm:"index;size:36" json:"category_id"`
	VendorID    string         `gorm:"index;size:36" json:"vendor_id"`
	PriceCents  int64          `gorm:"index" json:"price_cents"`
	Currency    string         `gorm:"size:8;default:\"USD\"" json:"currency"`
	SKU         string         `gorm:"uniqueIndex;size:64" json:"sku"`
	Active      bool           `gorm:"index" json:"active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// NewProduct creates a new Product with default values.
func NewProduct(name, description, categoryID, vendorID string, priceCents int64, currency, sku string, active bool) (*Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "untitled"
	}
	description = strings.TrimSpace(description)
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "USD"
	}
	sku = strings.TrimSpace(sku)

	product := &Product{
		ID:          uuid.NewString(),
		Name:        name,
		Description: description,
		CategoryID:  categoryID,
		VendorID:    vendorID,
		PriceCents:  priceCents,
		Currency:    currency,
		SKU:         sku,
		Active:      active,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	return product, nil
}
