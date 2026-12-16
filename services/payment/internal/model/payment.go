package model

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type PaymentAttempt struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	OrderRef    string         `gorm:"index;size:64" json:"order_ref"`
	CustomerID  string         `gorm:"index;size:36" json:"customer_id"`
	AmountCents int64          `json:"amount_cents"`
	Currency    string         `gorm:"size:8;default:\"USD\"" json:"currency"`
	Method      string         `gorm:"size:32" json:"method"`
	Status      string         `gorm:"index;size:32" json:"status"`
	ProviderRef string         `gorm:"size:128" json:"provider_ref"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewPaymentAttempt(orderRef, customerID string, amountCents int64, currency, method string) *PaymentAttempt {
	return &PaymentAttempt{
		ID:          uuid.NewString(),
		OrderRef:    strings.TrimSpace(orderRef),
		CustomerID:  strings.TrimSpace(customerID),
		AmountCents: amountCents,
		Currency:    strings.ToUpper(strings.TrimSpace(currency)),
		Method:      strings.TrimSpace(method),
		Status:      "pending",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
