package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "CASH"
	PaymentMethodQRIS     PaymentMethod = "QRIS"
	PaymentMethodTransfer PaymentMethod = "TRANSFER"
)

type SalesTransaction struct {
	ID             uuid.UUID       `json:"id"`
	SaleTime       time.Time       `json:"sale_time"`
	TotalAmount    decimal.Decimal `json:"total_amount"`
	TotalCOGS      decimal.Decimal `json:"total_cogs"`
	PaymentMethod  PaymentMethod   `json:"payment_method"`
	Notes          *string         `json:"notes,omitempty"`
	IsVoid         bool            `json:"is_void"`
	VoidReason     *string         `json:"void_reason,omitempty"`
	VoidedAt       *time.Time      `json:"voided_at,omitempty"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty"`
	Items          []SalesItem     `json:"items,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

type SalesItem struct {
	ID             uuid.UUID       `json:"id"`
	SaleID         uuid.UUID       `json:"sale_id"`
	VariantID      uuid.UUID       `json:"variant_id"`
	VariantLabel   string          `json:"variant_label,omitempty"`
	ProductName    string          `json:"product_name,omitempty"`
	Quantity       int             `json:"quantity"`
	UnitPrice      decimal.Decimal `json:"unit_price"`
	UnitCOGS       decimal.Decimal `json:"unit_cogs"`
	SubtotalAmount decimal.Decimal `json:"subtotal_amount"`
	SubtotalCOGS   decimal.Decimal `json:"subtotal_cogs"`
	CreatedAt      time.Time       `json:"created_at"`
}

type CreateSaleItemRequest struct {
	VariantID uuid.UUID `json:"variant_id"`
	Quantity  int       `json:"quantity"`
}

type CreateSaleRequest struct {
	PaymentMethod  PaymentMethod           `json:"payment_method"`
	Notes          *string                 `json:"notes,omitempty"`
	IdempotencyKey *string                 `json:"idempotency_key,omitempty"`
	Items          []CreateSaleItemRequest `json:"items"`
}

type VoidSaleRequest struct {
	Reason string `json:"reason"`
}
