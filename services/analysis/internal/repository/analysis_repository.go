package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/analysis/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateDashboard(ctx context.Context, dashboard *model.Dashboard) error
	GetDashboardByID(ctx context.Context, id string) (*model.Dashboard, error)
	ListDashboards(ctx context.Context, ownerID string, offset, limit int) ([]model.Dashboard, int64, error)
	UpdateDashboard(ctx context.Context, dashboard *model.Dashboard) error
	DeleteDashboard(ctx context.Context, id string) error
	GetSummary(ctx context.Context, fromTime, toTime int64) (*model.Summary, error)
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Dashboard{})
}

func (r *GormRepository) CreateDashboard(ctx context.Context, dashboard *model.Dashboard) error {
	err := r.db.WithContext(ctx).Create(dashboard).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetDashboardByID(ctx context.Context, id string) (*model.Dashboard, error) {
	var dashboard model.Dashboard
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&dashboard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &dashboard, nil
}

func (r *GormRepository) ListDashboards(ctx context.Context, ownerID string, offset, limit int) ([]model.Dashboard, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Dashboard{})
	if ownerID != "" {
		dbQuery = dbQuery.Where("owner_id = ?", ownerID)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var dashboards []model.Dashboard
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&dashboards).Error; err != nil {
		return nil, 0, err
	}
	return dashboards, total, nil
}

func (r *GormRepository) UpdateDashboard(ctx context.Context, dashboard *model.Dashboard) error {
	result := r.db.WithContext(ctx).Model(&model.Dashboard{}).Where("id = ?", dashboard.ID).Updates(map[string]any{
		"name":        dashboard.Name,
		"description": dashboard.Description,
		"owner_id":    dashboard.OwnerID,
		"config_json": dashboard.ConfigJSON,
		"updated_at":  dashboard.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteDashboard(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Dashboard{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) GetSummary(ctx context.Context, fromTime, toTime int64) (*model.Summary, error) {
	return &model.Summary{
		TotalRevenueCents: 0,
		TotalOrders:       0,
		ActiveCustomers:   0,
		ActiveVendors:     0,
		PendingPayments:   0,
		FromTime:          fromTime,
		ToTime:            toTime,
	}, nil
}
