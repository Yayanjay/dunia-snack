package domain

type SaleItem struct {
	ID             string `json:"id"`
	SaleID         string `json:"sale_id"`
	VariantID      string `json:"variant_id"`
	ProductName    string `json:"product_name"`
	VariantLabel   string `json:"variant_label"`
	Quantity       int64  `json:"quantity"`
	UnitPrice      int64  `json:"unit_price"`
	UnitCost       int64  `json:"unit_cost"`
	SubtotalAmount int64  `json:"subtotal_amount"`
	SubtotalCOGS   int64  `json:"subtotal_cogs"`
}

type Sale struct {
	ID             string     `json:"id"`
	SoldAt         string     `json:"sold_at"`
	SaleChannel    string     `json:"sale_channel"`
	PaymentMethod  string     `json:"payment_method"`
	TotalAmount    int64      `json:"total_amount"`
	TotalCOGS      int64      `json:"total_cogs"`
	GrossProfit    int64      `json:"gross_profit"`
	Notes          string     `json:"notes"`
	IsVoid         bool       `json:"is_void"`
	VoidedAt       *string    `json:"voided_at,omitempty"`
	VoidReason     *string    `json:"void_reason,omitempty"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty"`
	CreatedAt      string     `json:"created_at"`
	Items          []SaleItem `json:"items"`
}

type SaleItemInput struct {
	VariantID string `json:"variant_id"`
	Quantity  int64  `json:"quantity"`
}

type CreateSaleRequest struct {
	SaleChannel    string          `json:"sale_channel"`
	PaymentMethod  string          `json:"payment_method"`
	Notes          string          `json:"notes"`
	IdempotencyKey string          `json:"idempotency_key"`
	Items          []SaleItemInput `json:"items"`
}

type VoidSaleRequest struct {
	Reason string `json:"reason"`
}

type StockAdjustment struct {
	ID             string  `json:"id"`
	VariantID      *string `json:"variant_id,omitempty"`
	BulkPurchaseID *string `json:"bulk_purchase_id,omitempty"`
	Label          string  `json:"label"`
	AdjustmentType string  `json:"adjustment_type"`
	QuantityChange int64   `json:"quantity_change"`
	UnitLabel      string  `json:"unit_label"`
	CostAmount     int64   `json:"cost_amount"`
	ReferenceID    *string `json:"reference_id,omitempty"`
	Notes          string  `json:"notes"`
	CreatedAt      string  `json:"created_at"`
}

type CreateAdjustmentRequest struct {
	VariantID      string `json:"variant_id"`
	AdjustmentType string `json:"adjustment_type"` // OWNER_CONSUMPTION | WASTE_DAMAGE
	Quantity       int64  `json:"quantity"`
	Notes          string `json:"notes"`
}
