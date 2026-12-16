package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Dashboard struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Description string         `gorm:"size:1000" json:"description"`
	OwnerID     string         `gorm:"index;size:36" json:"owner_id"`
	ConfigJSON  string         `gorm:"type:text" json:"config_json"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Summary struct {
	TotalRevenueCents int64 `json:"total_revenue_cents"`
	TotalOrders       int64 `json:"total_orders"`
	ActiveCustomers   int64 `json:"active_customers"`
	ActiveVendors     int64 `json:"active_vendors"`
	PendingPayments   int64 `json:"pending_payments"`
	FromTime          int64 `json:"from_time"`
	ToTime            int64 `json:"to_time"`
}

func NewDashboard(name, description, ownerID, configJSON string) *Dashboard {
	return &Dashboard{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		OwnerID:     strings.TrimSpace(ownerID),
		ConfigJSON:  configJSON,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
