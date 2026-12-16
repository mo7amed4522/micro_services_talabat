package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Invoice struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Number      string         `gorm:"uniqueIndex;size:64" json:"number"`
	CustomerID  string         `gorm:"index;size:36" json:"customer_id"`
	AmountCents int64          `json:"amount_cents"`
	Currency    string         `gorm:"size:8;default:\"USD\"" json:"currency"`
	Status      string         `gorm:"index;size:32" json:"status"`
	IssuedAt    int64          `json:"issued_at"`
	DueAt       int64          `json:"due_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewInvoice(number, customerID string, amountCents int64, currency string, dueAt int64) *Invoice {
	return &Invoice{
		ID:          uuid.NewString(),
		Number:      strings.TrimSpace(number),
		CustomerID:  strings.TrimSpace(customerID),
		AmountCents: amountCents,
		Currency:    strings.ToUpper(strings.TrimSpace(currency)),
		Status:      "pending",
		IssuedAt:    time.Now().UTC().Unix(),
		DueAt:       dueAt,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

type LedgerEntry struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	Reference   string         `gorm:"index;size:64" json:"reference"`
	Account     string         `gorm:"index;size:64" json:"account"`
	AmountCents int64          `json:"amount_cents"`
	Currency    string         `gorm:"size:8;default:\"USD\"" json:"currency"`
	Direction   string         `gorm:"size:8" json:"direction"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewLedgerEntry(reference, account string, amountCents int64, currency, direction string) *LedgerEntry {
	return &LedgerEntry{
		ID:          uuid.NewString(),
		Reference:   strings.TrimSpace(reference),
		Account:     strings.TrimSpace(account),
		AmountCents: amountCents,
		Currency:    strings.ToUpper(strings.TrimSpace(currency)),
		Direction:   strings.ToLower(strings.TrimSpace(direction)),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
