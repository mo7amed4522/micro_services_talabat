package model

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Name        string         `gorm:"index;size:128;not null" json:"name"`
	Description string         `gorm:"size:1024" json:"description"`
	ParentID    string         `gorm:"index;size:36" json:"parent_id"`
	Active      bool           `gorm:"index;not null;default:true" json:"active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
