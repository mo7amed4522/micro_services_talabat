package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/accountant/internal/model"
	"talabat/services/accountant/internal/repository"
)

const (
	defaultPage    = int32(20)
	maxPageSize    = int32(100)
)

var validInvoiceStatuses = map[string]struct{}{
	"pending":   {},
	"paid":      {},
	"overdue":   {},
	"cancelled": {},
}

var validDirections = map[string]struct{}{
	"debit":  {},
	"credit": {},
}

type AccountantService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *AccountantService {
	return &AccountantService{repo: repo}
}

func (s *AccountantService) CreateInvoice(ctx context.Context, number, customerID string, amountCents int64, currency string, dueAt int64) (*model.Invoice, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	number = strings.TrimSpace(number)
	if number == "" {
		return nil, fmt.Errorf("%w: number is required", errs.ErrInvalidArgument)
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "USD"
	}
	if amountCents <= 0 {
		return nil, fmt.Errorf("%w: amount_cents is invalid", errs.ErrInvalidArgument)
	}
	invoice := model.NewInvoice(number, customerID, amountCents, currency, dueAt)
	if err := s.repo.CreateInvoice(ctx, invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

func (s *AccountantService) GetInvoice(ctx context.Context, id string) (*model.Invoice, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetInvoiceByID(ctx, id)
}

func (s *AccountantService) ListInvoices(ctx context.Context, page, pageSize int32, customerID, status string) ([]model.Invoice, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" {
		if _, ok := validInvoiceStatuses[status]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	invoices, total, err := s.repo.ListInvoices(ctx, customerID, status, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return invoices, total, normalizedPage, normalizedSize, nil
}

func (s *AccountantService) UpdateInvoice(ctx context.Context, id string, amountCents *int64, status *string, dueAt *int64) (*model.Invoice, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	invoice, err := s.repo.GetInvoiceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if amountCents != nil {
		if *amountCents <= 0 {
			return nil, fmt.Errorf("%w: amount_cents is invalid", errs.ErrInvalidArgument)
		}
		invoice.AmountCents = *amountCents
	}
	if status != nil {
		normalized := strings.ToLower(strings.TrimSpace(*status))
		if _, ok := validInvoiceStatuses[normalized]; !ok {
			return nil, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
		invoice.Status = normalized
	}
	if dueAt != nil {
		invoice.DueAt = *dueAt
	}
	invoice.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateInvoice(ctx, invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

func (s *AccountantService) DeleteInvoice(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetInvoiceByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteInvoice(ctx, id)
}

func (s *AccountantService) CreateLedgerEntry(ctx context.Context, reference, account string, amountCents int64, currency, direction string) (*model.LedgerEntry, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return nil, fmt.Errorf("%w: reference is required", errs.ErrInvalidArgument)
	}
	account = strings.TrimSpace(account)
	if account == "" {
		return nil, fmt.Errorf("%w: account is required", errs.ErrInvalidArgument)
	}
	direction = strings.ToLower(strings.TrimSpace(direction))
	if _, ok := validDirections[direction]; !ok {
		return nil, fmt.Errorf("%w: direction is invalid", errs.ErrInvalidArgument)
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "USD"
	}
	if amountCents <= 0 {
		return nil, fmt.Errorf("%w: amount_cents is invalid", errs.ErrInvalidArgument)
	}
	entry := model.NewLedgerEntry(reference, account, amountCents, currency, direction)
	if err := s.repo.CreateLedgerEntry(ctx, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *AccountantService) GetLedgerEntry(ctx context.Context, id string) (*model.LedgerEntry, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetLedgerEntryByID(ctx, id)
}

func (s *AccountantService) ListLedgerEntries(ctx context.Context, page, pageSize int32, account, reference string) ([]model.LedgerEntry, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	entries, total, err := s.repo.ListLedgerEntries(ctx, account, reference, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return entries, total, normalizedPage, normalizedSize, nil
}

func (s *AccountantService) UpdateLedgerEntry(ctx context.Context, id string, account *string, amountCents *int64, direction *string) (*model.LedgerEntry, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	entry, err := s.repo.GetLedgerEntryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if account != nil {
		trimmed := strings.TrimSpace(*account)
		if trimmed == "" {
			return nil, fmt.Errorf("%w: account is invalid", errs.ErrInvalidArgument)
		}
		entry.Account = trimmed
	}
	if amountCents != nil {
		if *amountCents <= 0 {
			return nil, fmt.Errorf("%w: amount_cents is invalid", errs.ErrInvalidArgument)
		}
		entry.AmountCents = *amountCents
	}
	if direction != nil {
		normalized := strings.ToLower(strings.TrimSpace(*direction))
		if _, ok := validDirections[normalized]; !ok {
			return nil, fmt.Errorf("%w: direction is invalid", errs.ErrInvalidArgument)
		}
		entry.Direction = normalized
	}
	entry.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateLedgerEntry(ctx, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *AccountantService) DeleteLedgerEntry(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetLedgerEntryByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteLedgerEntry(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}
