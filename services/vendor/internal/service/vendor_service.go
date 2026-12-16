package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/vendor-service/internal/model"
	"talabat/services/vendor-service/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage         = int32(20)
	maxPageSize         = int32(100)
	vendorRole          = "vendor"
	defaultVendorStatus = "pending"
)

var validStatuses = map[string]struct{}{
	"pending":   {},
	"approved":  {},
	"suspended": {},
	"rejected":  {},
}

type VendorService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *VendorService {
	return &VendorService{repo: repo}
}

func (s *VendorService) Create(ctx context.Context, ownerUserID, name, description, email, phone, address string) (*model.Vendor, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	ownerUserID = strings.TrimSpace(ownerUserID)
	if ownerUserID == "" || len(ownerUserID) > 36 {
		return nil, fmt.Errorf("%w: owner_user_id is invalid", errs.ErrInvalidArgument)
	}
	// A vendor principal may only create its own profile.
	if claims.Role == vendorRole && claims.RegisteredClaims.Subject != ownerUserID {
		return nil, errs.ErrPermissionDenied
	}
	name, err = normalizeName(name)
	if err != nil {
		return nil, err
	}
	email, err = normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if len(description) > 1024 || len(address) > 512 || len(phone) > 32 {
		return nil, fmt.Errorf("%w: description, phone, or address is too long", errs.ErrInvalidArgument)
	}
	now := time.Now().UTC()
	vendor := &model.Vendor{
		ID:          uuid.NewString(),
		OwnerUserID: ownerUserID,
		Name:        name,
		Description: strings.TrimSpace(description),
		Email:       email,
		Phone:       strings.TrimSpace(phone),
		Address:     strings.TrimSpace(address),
		Status:      defaultVendorStatus,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(ctx, vendor); err != nil {
		return nil, err
	}
	return vendor, nil
}

func (s *VendorService) Get(ctx context.Context, id string) (*model.Vendor, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	vendor, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, vendor); err != nil {
		return nil, err
	}
	return vendor, nil
}

func (s *VendorService) List(ctx context.Context, page, pageSize int32, status, query string) ([]model.Vendor, int64, int32, int32, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	// A vendor principal only sees its own profiles.
	ownerUserID := ""
	if claims.Role == vendorRole {
		ownerUserID = claims.RegisteredClaims.Subject
	}
	if status = strings.ToLower(strings.TrimSpace(status)); status != "" {
		if _, ok := validStatuses[status]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	vendors, total, err := s.repo.List(ctx, ownerUserID, status, query, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return vendors, total, normalizedPage, normalizedSize, nil
}

func (s *VendorService) Update(ctx context.Context, id string, name, description, email, phone, address, status *string) (*model.Vendor, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	vendor, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, vendor); err != nil {
		return nil, err
	}
	if name != nil {
		vendor.Name, err = normalizeName(*name)
		if err != nil {
			return nil, err
		}
	}
	if description != nil {
		if len(*description) > 1024 {
			return nil, fmt.Errorf("%w: description is too long", errs.ErrInvalidArgument)
		}
		vendor.Description = strings.TrimSpace(*description)
	}
	if email != nil {
		vendor.Email, err = normalizeEmail(*email)
		if err != nil {
			return nil, err
		}
	}
	if phone != nil {
		if len(*phone) > 32 {
			return nil, fmt.Errorf("%w: phone is too long", errs.ErrInvalidArgument)
		}
		vendor.Phone = strings.TrimSpace(*phone)
	}
	if address != nil {
		if len(*address) > 512 {
			return nil, fmt.Errorf("%w: address is too long", errs.ErrInvalidArgument)
		}
		vendor.Address = strings.TrimSpace(*address)
	}
	if status != nil {
		normalized, err := normalizeStatus(*status)
		if err != nil {
			return nil, err
		}
		// Status changes are approval decisions, so vendors cannot change their own status.
		if claims, ok := commonjwt.ClaimsFromContext(ctx); ok && claims.Role == vendorRole && normalized != vendor.Status {
			return nil, errs.ErrPermissionDenied
		}
		vendor.Status = normalized
	}
	if err := s.repo.Update(ctx, vendor); err != nil {
		return nil, err
	}
	return vendor, nil
}

func (s *VendorService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	vendor, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := checkOwnership(ctx, vendor); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

func checkOwnership(ctx context.Context, vendor *model.Vendor) error {
	claims, err := requireClaims(ctx)
	if err != nil {
		return err
	}
	if claims.Role == vendorRole && claims.RegisteredClaims.Subject != vendor.OwnerUserID {
		return errs.ErrPermissionDenied
	}
	return nil
}

func normalizeName(name string) (string, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" || len(normalized) > 128 {
		return "", fmt.Errorf("%w: name is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > 255 || strings.Count(normalized, "@") != 1 {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	parts := strings.SplitN(normalized, "@", 2)
	if parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeStatus(status string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(status))
	if _, ok := validStatuses[normalized]; !ok {
		return "", fmt.Errorf("%w: status must be pending, approved, suspended, or rejected", errs.ErrInvalidArgument)
	}
	return normalized, nil
}
