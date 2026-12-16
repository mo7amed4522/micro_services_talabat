package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/inventory/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateItem(ctx context.Context, item *model.InventoryItem) error
	GetItemByID(ctx context.Context, id string) (*model.InventoryItem, error)
	ListItems(ctx context.Context, productID, vendorID, warehouse string, offset, limit int) ([]model.InventoryItem, int64, error)
	UpdateItem(ctx context.Context, item *model.InventoryItem) error
	DeleteItem(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.InventoryItem{})
}

func (r *GormRepository) CreateItem(ctx context.Context, item *model.InventoryItem) error {
	err := r.db.WithContext(ctx).Create(item).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetItemByID(ctx context.Context, id string) (*model.InventoryItem, error) {
	var item model.InventoryItem
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) ListItems(ctx context.Context, productID, vendorID, warehouse string, offset, limit int) ([]model.InventoryItem, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.InventoryItem{})
	if productID != "" {
		dbQuery = dbQuery.Where("product_id = ?", productID)
	}
	if vendorID != "" {
		dbQuery = dbQuery.Where("vendor_id = ?", vendorID)
	}
	if warehouse != "" {
		dbQuery = dbQuery.Where("warehouse = ?", warehouse)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.InventoryItem
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) UpdateItem(ctx context.Context, item *model.InventoryItem) error {
	result := r.db.WithContext(ctx).Model(&model.InventoryItem{}).Where("id = ?", item.ID).Updates(map[string]any{
		"warehouse": item.Warehouse,
		"quantity":  item.Quantity,
		"reserved":  item.Reserved,
		"updated_at": item.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteItem(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.InventoryItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
