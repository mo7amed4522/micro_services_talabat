package model

import (
	"time"

	"gorm.io/gorm"
)

type Vendor struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	OwnerUserID string         `gorm:"index;size:36;not null" json:"owner_user_id"`
	Name        string         `gorm:"size:128;not null" json:"name"`
	Description string         `gorm:"size:1024" json:"description"`
	Email       string         `gorm:"index;size:255;not null" json:"email"`
	Phone       string         `gorm:"size:32" json:"phone"`
	Address     string         `gorm:"size:512" json:"address"`
	Status      string         `gorm:"index;size:32;not null" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
