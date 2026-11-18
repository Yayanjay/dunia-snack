package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	Notes         *string   `json:"notes,omitempty"`
	IsActive      bool      `json:"is_active"`
	VariantsCount int       `json:"variants_count,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RecipeItem struct {
	MaterialID   uuid.UUID       `json:"material_id"`
	MaterialName string          `json:"material_name,omitempty"`
	Quantity     int             `json:"quantity"`
	UnitCost     decimal.Decimal `json:"unit_cost,omitempty"`
}

type ProductVariant struct {
	ID                uuid.UUID       `json:"id"`
	ProductID         uuid.UUID       `json:"product_id"`
	ProductName       string          `json:"product_name,omitempty"`
	Label             string          `json:"label"`
	TargetWeightGrams decimal.Decimal `json:"target_weight_grams"`
	SellingPrice      decimal.Decimal `json:"selling_price"`
	CurrentStock      int             `json:"current_stock"`
	HPPLast           decimal.Decimal `json:"hpp_last"`
	MinStockAlert     int             `json:"min_stock_alert"`
	IsActive          bool            `json:"is_active"`
	Recipe            []RecipeItem    `json:"recipe,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type PackagingMaterial struct {
	ID            uuid.UUID       `json:"id"`
	Name          string          `json:"name"`
	Unit          string          `json:"unit"`
	UnitCost      decimal.Decimal `json:"unit_cost"`
	StockQuantity int             `json:"stock_quantity"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// Request DTOs

type CreateProductRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Notes    *string `json:"notes"`
}

type UpdateProductRequest struct {
	Name     *string `json:"name"`
	Category *string `json:"category"`
	Notes    *string `json:"notes"`
	IsActive *bool   `json:"is_active"`
}

type RecipeInput struct {
	MaterialID uuid.UUID `json:"material_id"`
	Quantity   int       `json:"quantity"`
}

type CreateVariantRequest struct {
	ProductID         uuid.UUID       `json:"product_id"`
	Label             string          `json:"label"`
	TargetWeightGrams decimal.Decimal `json:"target_weight_grams"`
	SellingPrice      decimal.Decimal `json:"selling_price"`
	MinStockAlert     *int            `json:"min_stock_alert"`
	Recipe            []RecipeInput   `json:"recipe"`
}

type UpdateVariantRequest struct {
	Label             *string          `json:"label"`
	TargetWeightGrams *decimal.Decimal `json:"target_weight_grams"`
	SellingPrice      *decimal.Decimal `json:"selling_price"`
	MinStockAlert     *int             `json:"min_stock_alert"`
	IsActive          *bool            `json:"is_active"`
}

type CreatePackagingRequest struct {
	Name          string          `json:"name"`
	Unit          string          `json:"unit"`
	UnitCost      decimal.Decimal `json:"unit_cost"`
	StockQuantity int             `json:"stock_quantity"`
}

type UpdatePackagingRequest struct {
	Name          *string          `json:"name"`
	Unit          *string          `json:"unit"`
	UnitCost      *decimal.Decimal `json:"unit_cost"`
	StockQuantity *int             `json:"stock_quantity"`
	IsActive      *bool            `json:"is_active"`
}
