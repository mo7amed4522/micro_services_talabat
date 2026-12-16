package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/product/internal/model"
	"talabat/services/product/internal/repository"
)

const (
	defaultPage    = int32(20)
	maxPageSize    = int32(100)
	maxNameLength  = 255
	maxSKULength   = 64
	maxPriceCents  = 100000000
	maxDescriptionLength = 10000
)

type ProductService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(ctx context.Context, name, description, categoryID, vendorID string, priceCents int64, currency, sku string) (*model.Product, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	_ = claims
	name = strings.TrimSpace(name)
	if name == "" {
		name = "untitled"
	}
	description = strings.TrimSpace(description)
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "USD"
	}
	sku = strings.TrimSpace(sku)
	if sku == "" || len(sku) > maxSKULength {
		return nil, fmt.Errorf("%w: sku is invalid", errs.ErrInvalidArgument)
	}
	if priceCents <= 0 || priceCents > maxPriceCents {
		return nil, fmt.Errorf("%w: price_cents is invalid", errs.ErrInvalidArgument)
	}
	product, err := model.NewProduct(name, description, categoryID, vendorID, priceCents, currency, sku, true)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateProduct(ctx, product); err != nil {
		if errors.Is(err, errs.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: sku already exists", errs.ErrAlreadyExists)
		}
		return nil, err
	}
	return product, nil
}

func (s *ProductService) GetProduct(ctx context.Context, id string) (*model.Product, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context, page, pageSize int32, categoryID, vendorID string, active bool) ([]model.Product, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	products, total, err := s.repo.ListProducts(ctx, categoryID, vendorID, active, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return products, total, normalizedPage, normalizedSize, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, id string, name, description *string, categoryID *string, priceCents *int64, currency *string, sku *string, active *bool) (*model.Product, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed != "" {
			product.Name = trimmed
		}
	}
	if description != nil {
		product.Description = strings.TrimSpace(*description)
	}
	if categoryID != nil {
		product.CategoryID = strings.TrimSpace(*categoryID)
	}
	if priceCents != nil {
		if *priceCents <= 0 || *priceCents > maxPriceCents {
			return nil, fmt.Errorf("%w: price_cents is invalid", errs.ErrInvalidArgument)
		}
		product.PriceCents = *priceCents
	}
	if currency != nil {
		normalized := strings.ToUpper(strings.TrimSpace(*currency))
		if normalized != "" {
			product.Currency = normalized
		}
	}
	if sku != nil {
		trimmed := strings.TrimSpace(*sku)
		if trimmed == "" || len(trimmed) > maxSKULength {
			return nil, fmt.Errorf("%w: sku is invalid", errs.ErrInvalidArgument)
		}
		product.SKU = trimmed
	}
	if active != nil {
		product.Active = *active
	}
	product.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateProduct(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetProductByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteProduct(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}
