package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/customer/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, customer *model.Customer) error
	GetByID(ctx context.Context, id string) (*model.Customer, error)
	// List filters by userID when it is not empty, by a case-insensitive name/email
	// query when it is not empty, and by active users when activeOnly is true.
	List(ctx context.Context, userID, query string, activeOnly bool, offset, limit int) ([]model.Customer, int64, error)
	Update(ctx context.Context, customer *model.Customer) error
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
	return db.AutoMigrate(&model.Customer{})
}

func (r *GormRepository) Create(ctx context.Context, customer *model.Customer) error {
	return r.db.WithContext(ctx).Create(customer).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id string) (*model.Customer, error) {
	var customer model.Customer
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &customer, nil
}

func (r *GormRepository) List(ctx context.Context, userID, query string, activeOnly bool, offset, limit int) ([]model.Customer, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Customer{})
	if userID != "" {
		dbQuery = dbQuery.Where("user_id = ?", userID)
	}
	if activeOnly {
		dbQuery = dbQuery.Where("active = ?", true)
	}
	if query = strings.TrimSpace(query); query != "" {
		pattern := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where("LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var customers []model.Customer
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&customers).Error; err != nil {
		return nil, 0, err
	}
	return customers, total, nil
}

func (r *GormRepository) Update(ctx context.Context, customer *model.Customer) error {
	result := r.db.WithContext(ctx).Model(&model.Customer{}).Where("id = ?", customer.ID).Updates(map[string]any{
		"first_name": customer.FirstName,
		"last_name":  customer.LastName,
		"email":      customer.Email,
		"phone":      customer.Phone,
		"address":    customer.Address,
		"active":     customer.Active,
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
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Customer{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
