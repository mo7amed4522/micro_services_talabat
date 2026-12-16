package model

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        string         `gorm:"primaryKey;size:36" json:"id"`
	UserID    string         `gorm:"index;size:36;not null" json:"user_id"`
	FirstName string         `gorm:"size:128;not null" json:"first_name"`
	LastName  string         `gorm:"size:128;not null" json:"last_name"`
	Email     string         `gorm:"index;size:255;not null" json:"email"`
	Phone     string         `gorm:"size:32" json:"phone"`
	Address   string         `gorm:"size:512" json:"address"`
	Active    bool           `gorm:"index;not null;default:true" json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
