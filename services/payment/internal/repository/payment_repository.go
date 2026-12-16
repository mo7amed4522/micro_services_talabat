package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/payment/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreatePaymentAttempt(ctx context.Context, attempt *model.PaymentAttempt) error
	GetPaymentAttemptByID(ctx context.Context, id string) (*model.PaymentAttempt, error)
	ListPaymentAttempts(ctx context.Context, status, customerID, orderRef string, offset, limit int) ([]model.PaymentAttempt, int64, error)
	UpdatePaymentAttempt(ctx context.Context, attempt *model.PaymentAttempt) error
	DeletePaymentAttempt(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.PaymentAttempt{})
}

func (r *GormRepository) CreatePaymentAttempt(ctx context.Context, attempt *model.PaymentAttempt) error {
	err := r.db.WithContext(ctx).Create(attempt).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetPaymentAttemptByID(ctx context.Context, id string) (*model.PaymentAttempt, error) {
	var attempt model.PaymentAttempt
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&attempt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &attempt, nil
}

func (r *GormRepository) ListPaymentAttempts(ctx context.Context, status, customerID, orderRef string, offset, limit int) ([]model.PaymentAttempt, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.PaymentAttempt{})
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	if customerID != "" {
		dbQuery = dbQuery.Where("customer_id = ?", customerID)
	}
	if orderRef != "" {
		dbQuery = dbQuery.Where("order_ref = ?", orderRef)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var attempts []model.PaymentAttempt
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&attempts).Error; err != nil {
		return nil, 0, err
	}
	return attempts, total, nil
}

func (r *GormRepository) UpdatePaymentAttempt(ctx context.Context, attempt *model.PaymentAttempt) error {
	result := r.db.WithContext(ctx).Model(&model.PaymentAttempt{}).Where("id = ?", attempt.ID).Updates(map[string]any{
		"status":       attempt.Status,
		"provider_ref": attempt.ProviderRef,
		"updated_at":   attempt.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeletePaymentAttempt(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.PaymentAttempt{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
