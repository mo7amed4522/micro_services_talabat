package model

import (
	"time"

	"gorm.io/gorm"
)

type Lead struct {
	ID         string         `gorm:"primaryKey;size:36" json:"id"`
	CustomerID string         `gorm:"index;size:36" json:"customer_id"`
	Name       string         `gorm:"size:128;not null" json:"name"`
	Email      string         `gorm:"size:255;not null" json:"email"`
	Phone      string         `gorm:"size:32" json:"phone"`
	Company    string         `gorm:"size:255" json:"company"`
	Source     string         `gorm:"size:64" json:"source"`
	Status     string         `gorm:"index;size:32;not null" json:"status"`
	AssignedTo string         `gorm:"index;size:36" json:"assigned_to"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type Interaction struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	LeadID    string    `gorm:"index;size:36;not null" json:"lead_id"`
	Channel   string    `gorm:"size:64;not null" json:"channel"`
	Note      string    `gorm:"size:2048" json:"note"`
	OwnerID   string    `gorm:"index;size:36;not null" json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}
