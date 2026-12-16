package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/content/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateContent(ctx context.Context, content *model.Content) error
	GetContentByID(ctx context.Context, id string) (*model.Content, error)
	// GetContentBySlug filters by slug when not empty.
	GetContentBySlug(ctx context.Context, slug string) (*model.Content, error)
	// ListContents filters by status and optional query string when they are not empty.
	ListContents(ctx context.Context, status, query string, offset, limit int) ([]model.Content, int64, error)
	UpdateContent(ctx context.Context, content *model.Content) error
	DeleteContent(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Migrate is for development and tests only. Production uses migrations.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Content{})
}

func (r *GormRepository) CreateContent(ctx context.Context, content *model.Content) error {
	err := r.db.WithContext(ctx).Create(content).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetContentByID(ctx context.Context, id string) (*model.Content, error) {
	var content model.Content
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&content).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &content, nil
}

func (r *GormRepository) GetContentBySlug(ctx context.Context, slug string) (*model.Content, error) {
	var content model.Content
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&content).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &content, nil
}

func (r *GormRepository) ListContents(ctx context.Context, status, query string, offset, limit int) ([]model.Content, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Content{})
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	if query != "" {
		dbQuery = dbQuery.Where("slug LIKE ? OR title LIKE ?", "%"+query+"%", "%"+query+"%")
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var contents []model.Content
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&contents).Error; err != nil {
		return nil, 0, err
	}
	return contents, total, nil
}

func (r *GormRepository) UpdateContent(ctx context.Context, content *model.Content) error {
	result := r.db.WithContext(ctx).Model(&model.Content{}).Where("id = ?", content.ID).Updates(map[string]any{
		"slug":         content.Slug,
		"title":        content.Title,
		"body":         content.Body,
		"status":       content.Status,
		"published_at": content.PublishedAt,
		"updated_at":   content.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteContent(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Content{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
