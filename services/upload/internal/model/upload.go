package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type UploadedFile struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	OwnerID     string         `gorm:"index;size:36" json:"owner_id"`
	FileName    string         `gorm:"size:255;not null" json:"file_name"`
	MimeType    string         `gorm:"size:128" json:"mime_type"`
	SizeBytes   int64          `json:"size_bytes"`
	URL         string         `gorm:"size:512" json:"url"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewUploadedFile(ownerID, fileName, mimeType string, sizeBytes int64) *UploadedFile {
	return &UploadedFile{
		ID:          uuid.NewString(),
		OwnerID:     strings.TrimSpace(ownerID),
		FileName:    strings.TrimSpace(fileName),
		MimeType:    strings.TrimSpace(mimeType),
		SizeBytes:   sizeBytes,
		URL:         "",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
