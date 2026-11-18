package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type LossBreakdown struct {
	OwnerTastingGramsCost decimal.Decimal `json:"owner_tasting_bulk_cost"`
	OwnerVariantPriveCost decimal.Decimal `json:"owner_variant_prive_cost"`
	WasteDamageCost       decimal.Decimal `json:"waste_damage_cost"`
	OpnameShrinkageCost   decimal.Decimal `json:"opname_shrinkage_cost"`
	TotalLossCost         decimal.Decimal `json:"total_loss_cost"`
}

type DashboardSummary struct {
	Revenue                 decimal.Decimal `json:"revenue"`
	COGS                    decimal.Decimal `json:"cogs"`
	GrossProfit             decimal.Decimal `json:"gross_profit"`
	GrossMarginPercent      decimal.Decimal `json:"gross_margin_percent"`
	TotalLosses             decimal.Decimal `json:"total_losses"`
	NetProfit               decimal.Decimal `json:"net_profit"`
	TotalDeskInventoryValue decimal.Decimal `json:"total_desk_inventory_value"`
	LossBreakdown           LossBreakdown   `json:"loss_breakdown"`
	FromDate                *time.Time      `json:"from_date,omitempty"`
	ToDate                  *time.Time      `json:"to_date,omitempty"`
}

type BestSellerSKU struct {
	VariantID     uuid.UUID       `json:"variant_id"`
	VariantLabel  string          `json:"variant_label"`
	ProductName   string          `json:"product_name"`
	UnitsSold     int             `json:"units_sold"`
	TotalRevenue  decimal.Decimal `json:"total_revenue"`
	TotalCOGS     decimal.Decimal `json:"total_cogs"`
	MarginPercent decimal.Decimal `json:"margin_percent"`
}

type LowStockSKU struct {
	VariantID     uuid.UUID       `json:"variant_id"`
	VariantLabel  string          `json:"variant_label"`
	ProductName   string          `json:"product_name"`
	CurrentStock  int             `json:"current_stock"`
	MinStockAlert int             `json:"min_stock_alert"`
	UnitPrice     decimal.Decimal `json:"unit_price"`
	HPPLast       decimal.Decimal `json:"hpp_last"`
}
