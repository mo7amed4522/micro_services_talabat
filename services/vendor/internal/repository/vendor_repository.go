package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/vendor-service/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, vendor *model.Vendor) error
	GetByID(ctx context.Context, id string) (*model.Vendor, error)
	// List filters by ownerUserID when not empty, by status when not empty,
	// and by a case-insensitive name/email query when not empty.
	List(ctx context.Context, ownerUserID, status, query string, offset, limit int) ([]model.Vendor, int64, error)
	Update(ctx context.Context, vendor *model.Vendor) error
	Delete(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Migrate is for development and tests only. Production uses migrations.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Vendor{})
}

func (r *GormRepository) Create(ctx context.Context, vendor *model.Vendor) error {
	return r.db.WithContext(ctx).Create(vendor).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*model.Vendor, error) {
	var vendor model.Vendor
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&vendor).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &vendor, nil
}

func (r *GormRepository) List(ctx context.Context, ownerUserID, status, query string, offset, limit int) ([]model.Vendor, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Vendor{})
	if ownerUserID != "" {
		dbQuery = dbQuery.Where("owner_user_id = ?", ownerUserID)
	}
	if status = strings.TrimSpace(status); status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	if query = strings.TrimSpace(query); query != "" {
		pattern := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var vendors []model.Vendor
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&vendors).Error; err != nil {
		return nil, 0, err
	}
	return vendors, total, nil
}

func (r *GormRepository) Update(ctx context.Context, vendor *model.Vendor) error {
	result := r.db.WithContext(ctx).Model(&model.Vendor{}).Where("id = ?", vendor.ID).Updates(map[string]any{
		"name":        vendor.Name,
		"description": vendor.Description,
		"email":       vendor.Email,
		"phone":       vendor.Phone,
		"address":     vendor.Address,
		"status":      vendor.Status,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Vendor{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
