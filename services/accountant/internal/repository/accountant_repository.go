package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/accountant/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateInvoice(ctx context.Context, invoice *model.Invoice) error
	GetInvoiceByID(ctx context.Context, id string) (*model.Invoice, error)
	ListInvoices(ctx context.Context, customerID, status string, offset, limit int) ([]model.Invoice, int64, error)
	UpdateInvoice(ctx context.Context, invoice *model.Invoice) error
	DeleteInvoice(ctx context.Context, id string) error

	CreateLedgerEntry(ctx context.Context, entry *model.LedgerEntry) error
	GetLedgerEntryByID(ctx context.Context, id string) (*model.LedgerEntry, error)
	ListLedgerEntries(ctx context.Context, account, reference string, offset, limit int) ([]model.LedgerEntry, int64, error)
	UpdateLedgerEntry(ctx context.Context, entry *model.LedgerEntry) error
	DeleteLedgerEntry(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Invoice{}, &model.LedgerEntry{})
}

func (r *GormRepository) CreateInvoice(ctx context.Context, invoice *model.Invoice) error {
	err := r.db.WithContext(ctx).Create(invoice).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetInvoiceByID(ctx context.Context, id string) (*model.Invoice, error) {
	var invoice model.Invoice
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&invoice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &invoice, nil
}

func (r *GormRepository) ListInvoices(ctx context.Context, customerID, status string, offset, limit int) ([]model.Invoice, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Invoice{})
	if customerID != "" {
		dbQuery = dbQuery.Where("customer_id = ?", customerID)
	}
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var invoices []model.Invoice
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&invoices).Error; err != nil {
		return nil, 0, err
	}
	return invoices, total, nil
}

func (r *GormRepository) UpdateInvoice(ctx context.Context, invoice *model.Invoice) error {
	result := r.db.WithContext(ctx).Model(&model.Invoice{}).Where("id = ?", invoice.ID).Updates(map[string]any{
		"amount_cents": invoice.AmountCents,
		"status":       invoice.Status,
		"due_at":       invoice.DueAt,
		"updated_at":   invoice.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteInvoice(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Invoice{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) CreateLedgerEntry(ctx context.Context, entry *model.LedgerEntry) error {
	err := r.db.WithContext(ctx).Create(entry).Error
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "unique constraint") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return errs.ErrAlreadyExists
	}
	return err
}

func (r *GormRepository) GetLedgerEntryByID(ctx context.Context, id string) (*model.LedgerEntry, error) {
	var entry model.LedgerEntry
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&entry).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &entry, nil
}

func (r *GormRepository) ListLedgerEntries(ctx context.Context, account, reference string, offset, limit int) ([]model.LedgerEntry, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.LedgerEntry{})
	if account != "" {
		dbQuery = dbQuery.Where("account = ?", account)
	}
	if reference != "" {
		dbQuery = dbQuery.Where("reference = ?", reference)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var entries []model.LedgerEntry
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&entries).Error; err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

func (r *GormRepository) UpdateLedgerEntry(ctx context.Context, entry *model.LedgerEntry) error {
	result := r.db.WithContext(ctx).Model(&model.LedgerEntry{}).Where("id = ?", entry.ID).Updates(map[string]any{
		"account":      entry.Account,
		"amount_cents": entry.AmountCents,
		"direction":    entry.Direction,
		"updated_at":   entry.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteLedgerEntry(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.LedgerEntry{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
