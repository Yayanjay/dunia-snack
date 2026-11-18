package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dunia-snack-erp/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type DashboardRepository struct {
	db *pgxpool.Pool
}

func NewDashboardRepository(db *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetSummary(ctx context.Context, from, to *time.Time) (*domain.DashboardSummary, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	var revenue, cogs decimal.Decimal
	salesQuery := `
		SELECT COALESCE(SUM(total_amount), 0), COALESCE(SUM(total_cogs), 0)
		FROM sales_transactions
		WHERE is_void = FALSE
		  AND ($1::timestamptz IS NULL OR sale_time >= $1)
		  AND ($2::timestamptz IS NULL OR sale_time <= $2)
	`
	err := r.db.QueryRow(ctx, salesQuery, from, to).Scan(&revenue, &cogs)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate sales: %w", err)
	}

	grossProfit := revenue.Sub(cogs)
	grossMarginPct := decimal.Zero
	if revenue.GreaterThan(decimal.Zero) {
		grossMarginPct = grossProfit.Div(revenue).Mul(decimal.NewFromInt(100)).Round(2)
	}

	// Losses breakdown
	var (
		tastingBulkCost decimal.Decimal
		priveVariantCost decimal.Decimal
		wasteDamageCost  decimal.Decimal
		shrinkageCost    decimal.Decimal
	)

	lossQuery := `
		SELECT 
			COALESCE(SUM(CASE WHEN adjustment_type = 'OWNER_CONSUMPTION' AND bulk_lot_id IS NOT NULL THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'OWNER_CONSUMPTION' AND variant_id IS NOT NULL THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'WASTE_DAMAGE' THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'AUDIT_SHRINKAGE' THEN cost_amount ELSE 0 END), 0)
		FROM stock_adjustments
		WHERE ($1::timestamptz IS NULL OR created_at >= $1)
		  AND ($2::timestamptz IS NULL OR created_at <= $2)
	`
	err = r.db.QueryRow(ctx, lossQuery, from, to).Scan(
		&tastingBulkCost, &priveVariantCost, &wasteDamageCost, &shrinkageCost,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate loss adjustments: %w", err)
	}

	totalLosses := tastingBulkCost.Add(priveVariantCost).Add(wasteDamageCost).Add(shrinkageCost)
	netProfit := grossProfit.Sub(totalLosses)

	// Total desk inventory valuation
	var inventoryValue decimal.Decimal
	invQuery := `
		SELECT COALESCE(SUM(current_stock * hpp_last), 0)
		FROM product_variants
		WHERE is_active = TRUE
	`
	err = r.db.QueryRow(ctx, invQuery).Scan(&inventoryValue)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate inventory valuation: %w", err)
	}

	return &domain.DashboardSummary{
		Revenue:                 revenue,
		COGS:                    cogs,
		GrossProfit:             grossProfit,
		GrossMarginPercent:      grossMarginPct,
		TotalLosses:             totalLosses,
		NetProfit:               netProfit,
		TotalDeskInventoryValue: inventoryValue,
		LossBreakdown: domain.LossBreakdown{
			OwnerTastingGramsCost: tastingBulkCost,
			OwnerVariantPriveCost: priveVariantCost,
			WasteDamageCost:       wasteDamageCost,
			OpnameShrinkageCost:   shrinkageCost,
			TotalLossCost:         totalLosses,
		},
		FromDate: from,
		ToDate:   to,
	}, nil
}

func (r *DashboardRepository) GetBestSellers(ctx context.Context, from, to *time.Time, limit int) ([]domain.BestSellerSKU, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	if limit <= 0 {
		limit = 10
	}

	query := `
		SELECT 
			si.variant_id, v.label AS variant_label, p.name AS product_name,
			SUM(si.quantity) AS units_sold,
			SUM(si.subtotal_amount) AS total_revenue,
			SUM(si.subtotal_cogs) AS total_cogs
		FROM sales_items si
		JOIN sales_transactions st ON st.id = si.sale_id
		JOIN product_variants v ON v.id = si.variant_id
		JOIN products p ON p.id = v.product_id
		WHERE st.is_void = FALSE
		  AND ($1::timestamptz IS NULL OR st.sale_time >= $1)
		  AND ($2::timestamptz IS NULL OR st.sale_time <= $2)
		GROUP BY si.variant_id, v.label, p.name
		ORDER BY units_sold DESC
		LIMIT $3
	`

	rows, err := r.db.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query best sellers: %w", err)
	}
	defer rows.Close()

	var result []domain.BestSellerSKU
	for rows.Next() {
		var (
			b domain.BestSellerSKU
			rev decimal.Decimal
			cogs decimal.Decimal
		)
		if err := rows.Scan(
			&b.VariantID, &b.VariantLabel, &b.ProductName,
			&b.UnitsSold, &rev, &cogs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan best seller: %w", err)
		}

		b.TotalRevenue = rev
		b.TotalCOGS = cogs
		if rev.GreaterThan(decimal.Zero) {
			b.MarginPercent = rev.Sub(cogs).Div(rev).Mul(decimal.NewFromInt(100)).Round(2)
		}
		result = append(result, b)
	}

	return result, rows.Err()
}

func (r *DashboardRepository) GetLowStockAlerts(ctx context.Context) ([]domain.LowStockSKU, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	query := `
		SELECT v.id, v.label, p.name, v.current_stock, v.min_stock_alert, v.selling_price, v.hpp_last
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.is_active = TRUE
		  AND v.current_stock <= v.min_stock_alert
		ORDER BY v.current_stock ASC, p.name ASC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query low stock SKUs: %w", err)
	}
	defer rows.Close()

	var result []domain.LowStockSKU
	for rows.Next() {
		var s domain.LowStockSKU
		if err := rows.Scan(
			&s.VariantID, &s.VariantLabel, &s.ProductName,
			&s.CurrentStock, &s.MinStockAlert, &s.UnitPrice, &s.HPPLast,
		); err != nil {
			return nil, fmt.Errorf("failed to scan low stock SKU: %w", err)
		}
		result = append(result, s)
	}

	return result, rows.Err()
}
