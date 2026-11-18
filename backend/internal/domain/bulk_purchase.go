package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type RawBulkLot struct {
	ID                   uuid.UUID       `json:"id"`
	ProductID            uuid.UUID       `json:"product_id"`
	ProductName          string          `json:"product_name,omitempty"`
	PurchaseDate         string          `json:"purchase_date"` // YYYY-MM-DD
	GrossWeightGrams     decimal.Decimal `json:"gross_weight_grams"`
	RemainingWeightGrams decimal.Decimal `json:"remaining_weight_grams"`
	TotalCost            decimal.Decimal `json:"total_cost"`
	CostPerGram          decimal.Decimal `json:"cost_per_gram"`
	VendorNote           *string         `json:"vendor_note,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
}

type CreateBulkPurchaseRequest struct {
	ProductID        *uuid.UUID      `json:"product_id"`
	SnackID          *uuid.UUID      `json:"snack_id"` // Alias for product_id
	PurchaseDate     string          `json:"purchase_date"` // YYYY-MM-DD
	GrossWeightGrams decimal.Decimal `json:"gross_weight_grams"`
	TotalCost        decimal.Decimal `json:"total_cost"`
	VendorNote       *string         `json:"vendor_note"`
}

func (r *CreateBulkPurchaseRequest) GetProductID() uuid.UUID {
	if r.ProductID != nil && *r.ProductID != uuid.Nil {
		return *r.ProductID
	}
	if r.SnackID != nil && *r.SnackID != uuid.Nil {
		return *r.SnackID
	}
	return uuid.Nil
}
