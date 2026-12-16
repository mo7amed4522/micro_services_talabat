package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/department/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, department *model.Department) error
	GetByID(ctx context.Context, id string) (*model.Department, error)
	// List filters by parentID when it is not empty, and by active departments
	// when activeOnly is true.
	List(ctx context.Context, parentID string, activeOnly bool, offset, limit int) ([]model.Department, int64, error)
	// NameExists reports whether another non-deleted department has the same name.
	NameExists(ctx context.Context, name, excludeID string) (bool, error)
	HasChildren(ctx context.Context, id string) (bool, error)
	Update(ctx context.Context, department *model.Department) error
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
	return db.AutoMigrate(&model.Department{})
}

func (r *GormRepository) Create(ctx context.Context, department *model.Department) error {
	return r.db.WithContext(ctx).Create(department).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*model.Department, error) {
	var department model.Department
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&department).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &department, nil
}

func (r *GormRepository) List(ctx context.Context, parentID string, activeOnly bool, offset, limit int) ([]model.Department, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Department{})
	if parentID != "" {
		dbQuery = dbQuery.Where("parent_id = ?", parentID)
	}
	if activeOnly {
		dbQuery = dbQuery.Where("active = ?", true)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var departments []model.Department
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&departments).Error; err != nil {
		return nil, 0, err
	}
	return departments, total, nil
}

func (r *GormRepository) NameExists(ctx context.Context, name, excludeID string) (bool, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Department{}).Where("LOWER(name) = ?", strings.ToLower(name))
	if excludeID != "" {
		dbQuery = dbQuery.Where("id <> ?", excludeID)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

func (r *GormRepository) HasChildren(ctx context.Context, id string) (bool, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&model.Department{}).Where("parent_id = ?", id).Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

func (r *GormRepository) Update(ctx context.Context, department *model.Department) error {
	result := r.db.WithContext(ctx).Model(&model.Department{}).Where("id = ?", department.ID).Updates(map[string]any{
		"name":        department.Name,
		"description": department.Description,
		"parent_id":   department.ParentID,
		"active":      department.Active,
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
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Department{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
