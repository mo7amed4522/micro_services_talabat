package model

import (
	"time"

	"gorm.io/gorm"
)

type Admin struct {
	ID           string         `gorm:"primaryKey;size:36" json:"id"`
	Email        string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Name         string         `gorm:"size:128;not null" json:"name"`
	Role         string         `gorm:"index;size:64;not null" json:"role"`
	Active       bool           `gorm:"not null;default:true" json:"active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Role struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:64;not null" json:"name"`
	Description string         `gorm:"size:255" json:"description"`
	Permissions []string       `gorm:"serializer:json;type:text" json:"permissions"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Policy is authorization configuration, not user data, so deletes are hard deletes.
// This lets a removed (role, resource, action) rule be created again later.
type Policy struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Role      string    `gorm:"uniqueIndex:idx_policy_unique;size:64;not null" json:"role"`
	Resource  string    `gorm:"uniqueIndex:idx_policy_unique;size:64;not null" json:"resource"`
	Action    string    `gorm:"uniqueIndex:idx_policy_unique;size:32;not null" json:"action"`
	CreatedAt time.Time `json:"created_at"`
}
