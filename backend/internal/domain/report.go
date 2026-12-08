package domain

type PaymentSplit struct {
	Cash     int64 `json:"cash"`
	QRIS     int64 `json:"qris"`
	Transfer int64 `json:"transfer"`
}

type ReportSeriesPoint struct {
	Label   string `json:"label"`
	Revenue int64  `json:"revenue"`
	Net     int64  `json:"net"`
}

type BestSellerItem struct {
	VariantID string `json:"variant_id"`
	Label     string `json:"label"`
	Units     int64  `json:"units"`
	Revenue   int64  `json:"revenue"`
	Profit    int64  `json:"profit"`
}

type ReportSummary struct {
	FromDate         string              `json:"from_date"`
	ToDate           string              `json:"to_date"`
	TxCount          int64               `json:"tx_count"`
	GrossIncome      int64               `json:"gross_income"`
	COGS             int64               `json:"cogs"`
	GrossProfit      int64               `json:"gross_profit"`
	OwnerConsumption int64               `json:"owner_consumption"`
	WasteDamage      int64               `json:"waste_damage"`
	AuditShrinkage   int64               `json:"audit_shrinkage"`
	AuditSurplus     int64               `json:"audit_surplus"`
	NetLoss          int64               `json:"net_loss"`
	NetIncome        int64               `json:"net_income"`
	MarginPct        int64               `json:"margin_pct"`
	PaymentSplit     PaymentSplit        `json:"payment_split"`
	PackAssetValue   int64               `json:"pack_asset_value"`
	BulkAssetValue   int64               `json:"bulk_asset_value"`
	PkgAssetValue    int64               `json:"pkg_asset_value"`
	TotalAssetValue  int64               `json:"total_asset_value"`
	CapitalTotal     int64               `json:"capital_total"`
	BestSellers      []BestSellerItem    `json:"best_sellers"`
	LowStockVariants []ProductVariant    `json:"low_stock_variants"`
	LowStockMaterials []PackagingMaterial `json:"low_stock_materials"`
	Series           []ReportSeriesPoint `json:"series"`
}
