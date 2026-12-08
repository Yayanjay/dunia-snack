package domain

import "github.com/shopspring/decimal"

type Product struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Notes     string `json:"notes"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type BOMItem struct {
	MaterialID   string          `json:"material_id"`
	MaterialName string          `json:"material_name,omitempty"`
	Unit         string          `json:"unit,omitempty"`
	AvgUnitCost  decimal.Decimal `json:"avg_unit_cost"`
	Quantity     int64           `json:"quantity"`
}

type BOMInput struct {
	MaterialID string `json:"material_id"`
	Quantity   int64  `json:"quantity"`
}

type ProductVariant struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	ProductName       string    `json:"product_name"`
	Category          string    `json:"category"`
	Label             string    `json:"label"`
	TargetWeightGrams int64     `json:"target_weight_grams"`
	SellingPrice      int64     `json:"selling_price"`
	HPPAvg            int64     `json:"hpp_avg"`
	HPPLast           int64     `json:"hpp_last"`
	CurrentStock      int64     `json:"current_stock"`
	MinStockAlert     int64     `json:"min_stock_alert"`
	IsActive          bool      `json:"is_active"`
	BOM               []BOMItem `json:"bom"`
	CreatedAt         string    `json:"created_at"`
	UpdatedAt         string    `json:"updated_at"`
}

type PackagingMaterial struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Unit          string          `json:"unit"`
	AvgUnitCost   decimal.Decimal `json:"avg_unit_cost"`
	CurrentStock  int64           `json:"current_stock"`
	MinStockAlert int64           `json:"min_stock_alert"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     string          `json:"created_at"`
	UpdatedAt     string          `json:"updated_at"`
}

type CreateProductRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Notes    string `json:"notes"`
}

type UpdateProductRequest struct {
	Name     *string `json:"name"`
	Category *string `json:"category"`
	Notes    *string `json:"notes"`
}

type CreateVariantRequest struct {
	ProductID         string     `json:"product_id"`
	Label             string     `json:"label"`
	TargetWeightGrams int64      `json:"target_weight_grams"`
	SellingPrice      int64      `json:"selling_price"`
	MinStockAlert     int64      `json:"min_stock_alert"`
	BOM               []BOMInput `json:"bom"`
}

type UpdateVariantRequest struct {
	Label             *string     `json:"label"`
	TargetWeightGrams *int64      `json:"target_weight_grams"`
	SellingPrice      *int64      `json:"selling_price"`
	MinStockAlert     *int64      `json:"min_stock_alert"`
	BOM               *[]BOMInput `json:"bom"`
}

type CreatePackagingMaterialRequest struct {
	Name          string `json:"name"`
	Unit          string `json:"unit"`
	MinStockAlert int64  `json:"min_stock_alert"`
}

type UpdatePackagingMaterialRequest struct {
	Name          *string `json:"name"`
	Unit          *string `json:"unit"`
	MinStockAlert *int64  `json:"min_stock_alert"`
}
