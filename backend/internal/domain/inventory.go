package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AdjustmentType string

const (
	AdjustmentOwnerConsumption AdjustmentType = "OWNER_CONSUMPTION"
	AdjustmentWasteDamage      AdjustmentType = "WASTE_DAMAGE"
	AdjustmentAuditShrinkage   AdjustmentType = "AUDIT_SHRINKAGE"
	AdjustmentAuditSurplus     AdjustmentType = "AUDIT_SURPLUS"
)

type StockAdjustment struct {
	ID             uuid.UUID       `json:"id"`
	VariantID      *uuid.UUID      `json:"variant_id,omitempty"`
	VariantLabel   *string         `json:"variant_label,omitempty"`
	BulkLotID      *uuid.UUID      `json:"bulk_lot_id,omitempty"`
	ProductName    *string         `json:"product_name,omitempty"`
	AdjustmentType AdjustmentType  `json:"adjustment_type"`
	Quantity       decimal.Decimal `json:"quantity"` // pack count for variant, grams for bulk
	CostAmount     decimal.Decimal `json:"cost_amount"`
	Notes          *string         `json:"notes,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

type CreateAdjustmentRequest struct {
	VariantID      *uuid.UUID     `json:"variant_id"`
	BulkLotID      *uuid.UUID     `json:"bulk_lot_id"`
	AdjustmentType AdjustmentType `json:"adjustment_type"`
	Quantity       decimal.Decimal `json:"quantity"`
	Notes          *string        `json:"notes"`
}

type StockOpname struct {
	ID                 uuid.UUID         `json:"id"`
	OpnameDate         time.Time         `json:"opname_date"`
	TotalShrinkageCost decimal.Decimal   `json:"total_shrinkage_cost"`
	TotalSurplusCost   decimal.Decimal   `json:"total_surplus_cost"`
	Notes              *string           `json:"notes,omitempty"`
	Items              []StockOpnameItem `json:"items,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
}

type StockOpnameItem struct {
	ID                   uuid.UUID       `json:"id"`
	OpnameID             uuid.UUID       `json:"opname_id"`
	VariantID            uuid.UUID       `json:"variant_id"`
	VariantLabel         string          `json:"variant_label,omitempty"`
	ProductName          string          `json:"product_name,omitempty"`
	SystemStock          int             `json:"system_stock"`
	PhysicalCount        int             `json:"physical_count"`
	DifferenceQty        int             `json:"difference_qty"` // physical - system
	UnitCost             decimal.Decimal `json:"unit_cost"`
	TotalDiscrepancyCost decimal.Decimal `json:"total_discrepancy_cost"`
	Notes                *string         `json:"notes,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
}

type CreateOpnameItemRequest struct {
	VariantID     uuid.UUID `json:"variant_id"`
	PhysicalCount int       `json:"physical_count"`
	Notes         *string   `json:"notes,omitempty"`
}

type CreateStockOpnameRequest struct {
	Notes *string                   `json:"notes"`
	Items []CreateOpnameItemRequest `json:"items"`
}
