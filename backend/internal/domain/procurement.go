package domain

import "github.com/shopspring/decimal"

type BulkPurchase struct {
	ID                   string          `json:"id"`
	ProductID            string          `json:"product_id"`
	ProductName          string          `json:"product_name"`
	PurchaseDate         string          `json:"purchase_date"`
	PackWeightGrams      int64           `json:"pack_weight_grams"`
	PackQty              int64           `json:"pack_qty"`
	UnitPackPrice        int64           `json:"unit_pack_price"`
	ShippingCost         int64           `json:"shipping_cost"`
	GrossWeightGrams     int64           `json:"gross_weight_grams"`
	RemainingWeightGrams int64           `json:"remaining_weight_grams"`
	TotalCost            int64           `json:"total_cost"`
	CostPerGram          decimal.Decimal `json:"cost_per_gram"`
	VendorNotes          string          `json:"vendor_notes"`
	CreatedAt            string          `json:"created_at"`
}

type CreateBulkPurchaseRequest struct {
	ProductID       string `json:"product_id"`
	PurchaseDate    string `json:"purchase_date"`
	PackWeightGrams int64  `json:"pack_weight_grams"`
	PackQty         int64  `json:"pack_qty"`
	UnitPackPrice   int64  `json:"unit_pack_price"`
	ShippingCost    int64  `json:"shipping_cost"`
	VendorNotes     string `json:"vendor_notes"`
}

type PackagingPurchase struct {
	ID            string          `json:"id"`
	MaterialID    string          `json:"material_id"`
	MaterialName  string          `json:"material_name"`
	PurchaseDate  string          `json:"purchase_date"`
	QuantityAdded int64           `json:"quantity_added"`
	TotalCost     int64           `json:"total_cost"`
	UnitCost      decimal.Decimal `json:"unit_cost"`
	VendorNotes   string          `json:"vendor_notes"`
	CreatedAt     string          `json:"created_at"`
}

type CreatePackagingPurchaseRequest struct {
	MaterialID    string `json:"material_id"`
	PurchaseDate  string `json:"purchase_date"`
	QuantityAdded int64  `json:"quantity_added"`
	TotalCost     int64  `json:"total_cost"`
	VendorNotes   string `json:"vendor_notes"`
}
