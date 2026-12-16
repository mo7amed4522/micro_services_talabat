package repository

import (
	"context"
	"errors"

	"talabat/common/errs"
	"talabat/services/hr/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, leaveRequest *model.LeaveRequest) error
	GetByID(ctx context.Context, id string) (*model.LeaveRequest, error)
	// List filters by employeeID and status when they are not empty.
	List(ctx context.Context, employeeID, status string, offset, limit int) ([]model.LeaveRequest, int64, error)
	Update(ctx context.Context, leaveRequest *model.LeaveRequest) error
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
	return db.AutoMigrate(&model.LeaveRequest{})
}

func (r *GormRepository) Create(ctx context.Context, leaveRequest *model.LeaveRequest) error {
	return r.db.WithContext(ctx).Create(leaveRequest).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*model.LeaveRequest, error) {
	var leaveRequest model.LeaveRequest
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&leaveRequest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &leaveRequest, nil
}

func (r *GormRepository) List(ctx context.Context, employeeID, status string, offset, limit int) ([]model.LeaveRequest, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.LeaveRequest{})
	if employeeID != "" {
		dbQuery = dbQuery.Where("employee_id = ?", employeeID)
	}
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var requests []model.LeaveRequest
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&requests).Error; err != nil {
		return nil, 0, err
	}
	return requests, total, nil
}

func (r *GormRepository) Update(ctx context.Context, leaveRequest *model.LeaveRequest) error {
	result := r.db.WithContext(ctx).Model(&model.LeaveRequest{}).Where("id = ?", leaveRequest.ID).Updates(map[string]any{
		"type":       leaveRequest.Type,
		"start_date": leaveRequest.StartDate,
		"end_date":   leaveRequest.EndDate,
		"reason":     leaveRequest.Reason,
		"status":     leaveRequest.Status,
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
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.LeaveRequest{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
