package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/payment/internal/model"
	"talabat/services/payment/internal/repository"
)

const (
	defaultPage    = int32(20)
	maxPageSize    = int32(100)
	maxStatusLen   = 32
)

var validPaymentStatuses = map[string]struct{}{
	"pending":   {},
	"success":   {},
	"failed":    {},
	"cancelled": {},
	"refunded":  {},
}

type PaymentService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) CreatePaymentAttempt(ctx context.Context, orderRef, customerID string, amountCents int64, currency, method string) (*model.PaymentAttempt, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	orderRef = strings.TrimSpace(orderRef)
	if orderRef == "" {
		return nil, fmt.Errorf("%w: order_ref is required", errs.ErrInvalidArgument)
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "USD"
	}
	method = strings.TrimSpace(method)
	if method == "" {
		return nil, fmt.Errorf("%w: method is required", errs.ErrInvalidArgument)
	}
	if amountCents <= 0 {
		return nil, fmt.Errorf("%w: amount_cents is invalid", errs.ErrInvalidArgument)
	}
	attempt := model.NewPaymentAttempt(orderRef, customerID, amountCents, currency, method)
	if err := s.repo.CreatePaymentAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

func (s *PaymentService) GetPaymentAttempt(ctx context.Context, id string) (*model.PaymentAttempt, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetPaymentAttemptByID(ctx, id)
}

func (s *PaymentService) ListPaymentAttempts(ctx context.Context, page, pageSize int32, status, customerID, orderRef string) ([]model.PaymentAttempt, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" {
		if _, ok := validPaymentStatuses[status]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	attempts, total, err := s.repo.ListPaymentAttempts(ctx, status, customerID, orderRef, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return attempts, total, normalizedPage, normalizedSize, nil
}

func (s *PaymentService) UpdatePaymentAttempt(ctx context.Context, id string, status *string, providerRef *string) (*model.PaymentAttempt, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	attempt, err := s.repo.GetPaymentAttemptByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if status != nil {
		normalized := strings.ToLower(strings.TrimSpace(*status))
		if _, ok := validPaymentStatuses[normalized]; !ok {
			return nil, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
		attempt.Status = normalized
	}
	if providerRef != nil {
		attempt.ProviderRef = strings.TrimSpace(*providerRef)
	}
	attempt.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdatePaymentAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

func (s *PaymentService) DeletePaymentAttempt(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetPaymentAttemptByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeletePaymentAttempt(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}
