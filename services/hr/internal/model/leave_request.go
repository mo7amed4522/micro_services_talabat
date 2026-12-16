package model

import (
	"time"

	"gorm.io/gorm"
)

type LeaveRequest struct {
	ID         string         `gorm:"primaryKey;size:36" json:"id"`
	EmployeeID string         `gorm:"index;size:36;not null" json:"employee_id"`
	Type       string         `gorm:"size:64;not null" json:"type"`
	StartDate  int64          `gorm:"not null" json:"start_date"`
	EndDate    int64          `gorm:"not null" json:"end_date"`
	Reason     string         `gorm:"size:1024" json:"reason"`
	Status     string         `gorm:"index;size:32;not null" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
