package repository

import (
	"context"
	"errors"

	"talabat/common/errs"
	"talabat/services/employee/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, employee *model.Employee) error
	GetByID(ctx context.Context, id string) (*model.Employee, error)
	// List filters by userID when it is not empty, by departmentID when it is
	// not empty, and by active employees when activeOnly is true.
	List(ctx context.Context, userID, departmentID string, activeOnly bool, offset, limit int) ([]model.Employee, int64, error)
	Update(ctx context.Context, employee *model.Employee) error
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
	return db.AutoMigrate(&model.Employee{})
}

func (r *GormRepository) Create(ctx context.Context, employee *model.Employee) error {
	return r.db.WithContext(ctx).Create(employee).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*model.Employee, error) {
	var employee model.Employee
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&employee).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &employee, nil
}

func (r *GormRepository) List(ctx context.Context, userID, departmentID string, activeOnly bool, offset, limit int) ([]model.Employee, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Employee{})
	if userID != "" {
		dbQuery = dbQuery.Where("user_id = ?", userID)
	}
	if departmentID != "" {
		dbQuery = dbQuery.Where("department_id = ?", departmentID)
	}
	if activeOnly {
		dbQuery = dbQuery.Where("active = ?", true)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var employees []model.Employee
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&employees).Error; err != nil {
		return nil, 0, err
	}
	return employees, total, nil
}

func (r *GormRepository) Update(ctx context.Context, employee *model.Employee) error {
	result := r.db.WithContext(ctx).Model(&model.Employee{}).Where("id = ?", employee.ID).Updates(map[string]any{
		"first_name":    employee.FirstName,
		"last_name":     employee.LastName,
		"email":         employee.Email,
		"phone":         employee.Phone,
		"department_id": employee.DepartmentID,
		"position":      employee.Position,
		"active":        employee.Active,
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
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Employee{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
