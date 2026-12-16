package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"talabat/common/errs"
	"talabat/services/product/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	GetProductByID(ctx context.Context, id string) (*model.Product, error)
	GetProductBySKU(ctx context.Context, sku string) (*model.Product, error)
	ListProducts(ctx context.Context, categoryID, vendorID string, active bool, offset, limit int) ([]model.Product, int64, error)
	UpdateProduct(ctx context.Context, product *model.Product) error
	DeleteProduct(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Migrate is for development and tests only. Production uses migrations.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Product{})
}

func (r *GormRepository) CreateProduct(ctx context.Context, product *model.Product) error {
	err := r.db.WithContext(ctx).Create(product).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetProductByID(ctx context.Context, id string) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &product, nil
}

func (r *GormRepository) GetProductBySKU(ctx context.Context, sku string) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &product, nil
}

func (r *GormRepository) ListProducts(ctx context.Context, categoryID, vendorID string, active bool, offset, limit int) ([]model.Product, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Product{})
	if categoryID != "" {
		dbQuery = dbQuery.Where("category_id = ?", categoryID)
	}
	if vendorID != "" {
		dbQuery = dbQuery.Where("vendor_id = ?", vendorID)
	}
	if active {
		dbQuery = dbQuery.Where("active = ?", true)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var products []model.Product
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *GormRepository) UpdateProduct(ctx context.Context, product *model.Product) error {
	result := r.db.WithContext(ctx).Model(&model.Product{}).Where("id = ?", product.ID).Updates(map[string]any{
		"name":        product.Name,
		"description": product.Description,
		"category_id": product.CategoryID,
		"vendor_id":   product.VendorID,
		"price_cents": product.PriceCents,
		"currency":    product.Currency,
		"sku":         product.SKU,
		"active":      product.Active,
		"updated_at":  time.Now().UTC(),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteProduct(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Product{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
