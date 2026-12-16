package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/inventory/internal/model"
	"talabat/services/inventory/internal/repository"
)

const (
	defaultPage     = int32(20)
	maxPageSize     = int32(100)
	maxWarehouseLen = 128
)

type InventoryService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) CreateItem(ctx context.Context, productID, vendorID, warehouse string, quantity int32) (*model.InventoryItem, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	warehouse = strings.TrimSpace(warehouse)
	if warehouse == "" || len(warehouse) > maxWarehouseLen {
		return nil, fmt.Errorf("%w: warehouse is invalid", errs.ErrInvalidArgument)
	}
	if quantity < 0 {
		return nil, fmt.Errorf("%w: quantity is invalid", errs.ErrInvalidArgument)
	}
	item := model.NewInventoryItem(productID, vendorID, warehouse, quantity)
	if err := s.repo.CreateItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *InventoryService) GetItem(ctx context.Context, id string) (*model.InventoryItem, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *InventoryService) ListItems(ctx context.Context, page, pageSize int32, productID, vendorID, warehouse string) ([]model.InventoryItem, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	items, total, err := s.repo.ListItems(ctx, productID, vendorID, warehouse, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return items, total, normalizedPage, normalizedSize, nil
}

func (s *InventoryService) UpdateItem(ctx context.Context, id string, warehouse *string, quantity *int32, reserved *int32) (*model.InventoryItem, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if warehouse != nil {
		trimmed := strings.TrimSpace(*warehouse)
		if trimmed == "" || len(trimmed) > maxWarehouseLen {
			return nil, fmt.Errorf("%w: warehouse is invalid", errs.ErrInvalidArgument)
		}
		item.Warehouse = trimmed
	}
	if quantity != nil {
		if *quantity < 0 {
			return nil, fmt.Errorf("%w: quantity is invalid", errs.ErrInvalidArgument)
		}
		item.Quantity = *quantity
	}
	if reserved != nil {
		if *reserved < 0 {
			return nil, fmt.Errorf("%w: reserved is invalid", errs.ErrInvalidArgument)
		}
		item.Reserved = *reserved
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *InventoryService) DeleteItem(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetItemByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteItem(ctx, id)
}

func (s *InventoryService) AdjustStock(ctx context.Context, id string, delta int32, reason string) (*model.InventoryItem, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	newQty := item.Quantity + delta
	if newQty < 0 {
		return nil, fmt.Errorf("%w: insufficient stock", errs.ErrInvalidArgument)
	}
	item.Quantity = newQty
	item.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}
