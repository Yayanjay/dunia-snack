package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type RepackingBatch struct {
	ID                 uuid.UUID         `json:"id"`
	BulkLotID          uuid.UUID         `json:"bulk_lot_id"`
	ProductName        string            `json:"product_name,omitempty"`
	BatchDate          time.Time         `json:"batch_date"`
	WeightUsedGrams    decimal.Decimal   `json:"weight_used_grams"`
	WasteWeightGrams   decimal.Decimal   `json:"waste_weight_grams"`
	OwnerTastingGrams  decimal.Decimal   `json:"owner_tasting_grams"`
	TotalPackagingCost decimal.Decimal   `json:"total_packaging_cost"`
	TotalBatchCost     decimal.Decimal   `json:"total_batch_cost"`
	Notes              *string           `json:"notes,omitempty"`
	Outputs            []RepackingOutput `json:"outputs,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
}

type RepackingOutput struct {
	ID            uuid.UUID       `json:"id"`
	BatchID       uuid.UUID       `json:"batch_id"`
	VariantID     uuid.UUID       `json:"variant_id"`
	VariantLabel  string          `json:"variant_label,omitempty"`
	UnitsProduced int             `json:"units_produced"`
	UnitHPP       decimal.Decimal `json:"unit_hpp"`
	NewStock      int             `json:"new_stock,omitempty"`
}

type RepackingBatchOutputItemRequest struct {
	VariantID     uuid.UUID `json:"variant_id"`
	UnitsProduced int       `json:"units_produced"`
}

type CreateRepackingRequest struct {
	BulkPurchaseID    *uuid.UUID                        `json:"bulk_purchase_id"`
	BulkLotID         *uuid.UUID                        `json:"bulk_lot_id"`
	WeightUsedGrams   decimal.Decimal                   `json:"weight_used_grams"`
	WasteWeightGrams  decimal.Decimal                   `json:"waste_weight_grams"`
	OwnerTastingGrams decimal.Decimal                   `json:"owner_tasting_grams"`
	Outputs           []RepackingBatchOutputItemRequest `json:"outputs"`
	Notes             *string                           `json:"notes"`
}

func (r *CreateRepackingRequest) GetBulkLotID() uuid.UUID {
	if r.BulkLotID != nil && *r.BulkLotID != uuid.Nil {
		return *r.BulkLotID
	}
	if r.BulkPurchaseID != nil && *r.BulkPurchaseID != uuid.Nil {
		return *r.BulkPurchaseID
	}
	return uuid.Nil
}

type RepackingBatchResult struct {
	BatchID                    uuid.UUID         `json:"batch_id"`
	BulkLotRemainingGrams      decimal.Decimal   `json:"bulk_lot_remaining_grams"`
	Outputs                    []RepackingOutput `json:"outputs"`
	OwnerTastingAdjustmentCost decimal.Decimal   `json:"owner_tasting_adjustment_cost"`
}
