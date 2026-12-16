package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/customer/internal/model"
	"talabat/services/customer/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage  = int32(20)
	maxPageSize  = int32(100)
	customerRole = "customer"
)

type CustomerService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) Create(ctx context.Context, userID, firstName, lastName, email, phone, address string) (*model.Customer, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	userID = strings.TrimSpace(userID)
	if userID == "" || len(userID) > 36 {
		return nil, fmt.Errorf("%w: user_id is invalid", errs.ErrInvalidArgument)
	}
	// A customer principal may only create its own profile.
	if claims.Role == customerRole && claims.RegisteredClaims.Subject != userID {
		return nil, errs.ErrPermissionDenied
	}
	firstName, err = normalizeName(firstName, "first_name")
	if err != nil {
		return nil, err
	}
	lastName, err = normalizeName(lastName, "last_name")
	if err != nil {
		return nil, err
	}
	email, err = normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	customer := &model.Customer{
		ID:        uuid.NewString(),
		UserID:    userID,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     strings.TrimSpace(phone),
		Address:   strings.TrimSpace(address),
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) Get(ctx context.Context, id string) (*model.Customer, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) List(ctx context.Context, page, pageSize int32, query string, activeOnly bool) ([]model.Customer, int64, int32, int32, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	// A customer principal only sees its own profiles.
	userID := ""
	if claims.Role == customerRole {
		userID = claims.RegisteredClaims.Subject
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	customers, total, err := s.repo.List(ctx, userID, query, activeOnly, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return customers, total, normalizedPage, normalizedSize, nil
}

func (s *CustomerService) Update(ctx context.Context, id string, firstName, lastName, email, phone, address *string, active *bool) (*model.Customer, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, customer); err != nil {
		return nil, err
	}
	if firstName != nil {
		customer.FirstName, err = normalizeName(*firstName, "first_name")
		if err != nil {
			return nil, err
		}
	}
	if lastName != nil {
		customer.LastName, err = normalizeName(*lastName, "last_name")
		if err != nil {
			return nil, err
		}
	}
	if email != nil {
		customer.Email, err = normalizeEmail(*email)
		if err != nil {
			return nil, err
		}
	}
	if phone != nil {
		customer.Phone = strings.TrimSpace(*phone)
	}
	if address != nil {
		customer.Address = strings.TrimSpace(*address)
	}
	if active != nil {
		customer.Active = *active
	}
	if err := s.repo.Update(ctx, customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := checkOwnership(ctx, customer); err != nil {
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

func checkOwnership(ctx context.Context, customer *model.Customer) error {
	claims, err := requireClaims(ctx)
	if err != nil {
		return err
	}
	if claims.Role == customerRole && claims.RegisteredClaims.Subject != customer.UserID {
		return errs.ErrPermissionDenied
	}
	return nil
}

func normalizeName(value, field string) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized) > 128 {
		return "", fmt.Errorf("%w: %s is invalid", errs.ErrInvalidArgument, field)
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
