package domain

type StockOpnameItem struct {
	ID              string `json:"id"`
	OpnameID        string `json:"opname_id"`
	VariantID       string `json:"variant_id"`
	ProductName     string `json:"product_name"`
	VariantLabel    string `json:"variant_label"`
	SystemStock     int64  `json:"system_stock"`
	PhysicalCount   int64  `json:"physical_count"`
	HonestySoldQty  int64  `json:"honesty_sold_qty"`
	VarianceQty     int64  `json:"variance_qty"`
	UnitCost        int64  `json:"unit_cost"`
	DiscrepancyCost int64  `json:"discrepancy_cost"`
}

type StockOpname struct {
	ID                  string            `json:"id"`
	OpnameDate          string            `json:"opname_date"`
	HonestySaleID       *string           `json:"honesty_sale_id,omitempty"`
	TotalHonestyRevenue int64             `json:"total_honesty_revenue"`
	TotalShrinkageCost  int64             `json:"total_shrinkage_cost"`
	TotalSurplusCost    int64             `json:"total_surplus_cost"`
	Notes               string            `json:"notes"`
	CreatedAt           string            `json:"created_at"`
	Items               []StockOpnameItem `json:"items"`
}

type OpnameItemInput struct {
	VariantID      string `json:"variant_id"`
	PhysicalCount  int64  `json:"physical_count"`
	HonestySoldQty int64  `json:"honesty_sold_qty"`
}

type CreateOpnameRequest struct {
	PaymentMethod string            `json:"payment_method"` // CASH | QRIS | TRANSFER
	Notes         string            `json:"notes"`
	Items         []OpnameItemInput `json:"items"`
}
