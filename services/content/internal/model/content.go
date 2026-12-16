package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Content struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Slug        string         `gorm:"uniqueIndex;size:128;not null" json:"slug"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Body        string         `gorm:"size:10000" json:"body"`
	Status      string         `gorm:"index;size:32;not null" json:"status"`
	AuthorID    string         `gorm:"index;size:36" json:"author_id"`
	PublishedAt int64          `gorm:"index" json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// NewContent creates a new Content with default values.
func NewContent(slug, title, body, authorID string) (*Content, error) {
	slug = strings.TrimSpace(slug)
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	content := &Content{
		ID:          uuid.NewString(),
		Slug:        slug,
		Title:       title,
		Body:        body,
		Status:      "draft",
		AuthorID:    authorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		PublishedAt: 0,
	}
	return content, nil
}
