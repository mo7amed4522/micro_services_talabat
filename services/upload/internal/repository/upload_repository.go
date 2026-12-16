package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/upload/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateFile(ctx context.Context, file *model.UploadedFile) error
	GetFileByID(ctx context.Context, id string) (*model.UploadedFile, error)
	ListFiles(ctx context.Context, ownerID, mimeType string, offset, limit int) ([]model.UploadedFile, int64, error)
	DeleteFile(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.UploadedFile{})
}

func (r *GormRepository) CreateFile(ctx context.Context, file *model.UploadedFile) error {
	err := r.db.WithContext(ctx).Create(file).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetFileByID(ctx context.Context, id string) (*model.UploadedFile, error) {
	var file model.UploadedFile
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&file).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &file, nil
}

func (r *GormRepository) ListFiles(ctx context.Context, ownerID, mimeType string, offset, limit int) ([]model.UploadedFile, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.UploadedFile{})
	if ownerID != "" {
		dbQuery = dbQuery.Where("owner_id = ?", ownerID)
	}
	if mimeType != "" {
		dbQuery = dbQuery.Where("mime_type = ?", mimeType)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var files []model.UploadedFile
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, 0, err
	}
	return files, total, nil
}

func (r *GormRepository) DeleteFile(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.UploadedFile{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
