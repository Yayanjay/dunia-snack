package repository

import (
	"context"
	"database/sql"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/shopspring/decimal"
)

type ReportRepository struct {
	db      *sql.DB
	catalog *CatalogRepository
}

func NewReportRepository(db *sql.DB, catalog *CatalogRepository) *ReportRepository {
	return &ReportRepository{db: db, catalog: catalog}
}

func (r *ReportRepository) GetSummary(
	ctx context.Context,
	fromTS, toTS string,
	fromDate, toDate string,
	tzOffsetMinutes int,
) (*domain.ReportSummary, error) {
	summary := &domain.ReportSummary{
		FromDate:          fromDate,
		ToDate:            toDate,
		BestSellers:       make([]domain.BestSellerItem, 0),
		LowStockVariants:  make([]domain.ProductVariant, 0),
		LowStockMaterials: make([]domain.PackagingMaterial, 0),
		Series:            make([]domain.ReportSeriesPoint, 0),
	}

	// 1. Sales totals & Payment Split (valid sales only).
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(1),
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(total_cogs), 0),
			COALESCE(SUM(CASE WHEN payment_method = 'CASH' THEN total_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN payment_method = 'QRIS' THEN total_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN payment_method = 'TRANSFER' THEN total_amount ELSE 0 END), 0)
		FROM sales
		WHERE is_void = 0 AND sold_at >= ? AND sold_at <= ?
	`, fromTS, toTS).Scan(
		&summary.TxCount,
		&summary.GrossIncome,
		&summary.COGS,
		&summary.PaymentSplit.Cash,
		&summary.PaymentSplit.QRIS,
		&summary.PaymentSplit.Transfer,
	)
	if err != nil {
		return nil, err
	}
	summary.GrossProfit = summary.GrossIncome - summary.COGS

	// 2. Adjustments & Losses (excluding SALE_VOID).
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN adjustment_type = 'OWNER_CONSUMPTION' THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'WASTE_DAMAGE' THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'AUDIT_SHRINKAGE' THEN cost_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN adjustment_type = 'AUDIT_SURPLUS' THEN cost_amount ELSE 0 END), 0)
		FROM stock_adjustments
		WHERE created_at >= ? AND created_at <= ?
	`, fromTS, toTS).Scan(
		&summary.OwnerConsumption,
		&summary.WasteDamage,
		&summary.AuditShrinkage,
		&summary.AuditSurplus,
	)
	if err != nil {
		return nil, err
	}

	summary.NetLoss = summary.OwnerConsumption + summary.WasteDamage + summary.AuditShrinkage - summary.AuditSurplus
	summary.NetIncome = summary.GrossProfit - summary.NetLoss
	if summary.GrossIncome > 0 {
		summary.MarginPct = decimal.NewFromInt(summary.NetIncome).
			Mul(decimal.NewFromInt(100)).
			DivRound(decimal.NewFromInt(summary.GrossIncome), 0).
			IntPart()
	}

	// 3. Capital spend within [fromDate, toDate].
	var bulkCap, pkgCap int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0)
		FROM bulk_purchases
		WHERE purchase_date >= ? AND purchase_date <= ?
	`, fromDate, toDate).Scan(&bulkCap); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_cost), 0)
		FROM packaging_purchases
		WHERE purchase_date >= ? AND purchase_date <= ?
	`, fromDate, toDate).Scan(&pkgCap); err != nil {
		return nil, err
	}
	summary.CapitalTotal = bulkCap + pkgCap

	// 4. Current Stock Asset Valuation (using decimal math, zero float64).
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(current_stock * hpp_avg), 0)
		FROM product_variants
		WHERE is_active = 1
	`).Scan(&summary.PackAssetValue); err != nil {
		return nil, err
	}

	bulkRows, err := r.db.QueryContext(ctx, `
		SELECT remaining_weight_grams, cost_per_gram
		FROM bulk_purchases
		WHERE remaining_weight_grams > 0
	`)
	if err != nil {
		return nil, err
	}
	bulkAssetDec := decimal.Zero
	for bulkRows.Next() {
		var rem int64
		var cpgStr string
		if err := bulkRows.Scan(&rem, &cpgStr); err != nil {
			bulkRows.Close()
			return nil, err
		}
		cpg, err := decimal.NewFromString(cpgStr)
		if err != nil {
			bulkRows.Close()
			return nil, err
		}
		bulkAssetDec = bulkAssetDec.Add(decimal.NewFromInt(rem).Mul(cpg))
	}
	if err := bulkRows.Err(); err != nil {
		bulkRows.Close()
		return nil, err
	}
	bulkRows.Close()
	summary.BulkAssetValue = bulkAssetDec.Round(0).IntPart()

	pkgRows, err := r.db.QueryContext(ctx, `
		SELECT current_stock, avg_unit_cost
		FROM packaging_materials
		WHERE is_active = 1 AND current_stock > 0
	`)
	if err != nil {
		return nil, err
	}
	pkgAssetDec := decimal.Zero
	for pkgRows.Next() {
		var stk int64
		var avgStr string
		if err := pkgRows.Scan(&stk, &avgStr); err != nil {
			pkgRows.Close()
			return nil, err
		}
		avg, err := decimal.NewFromString(avgStr)
		if err != nil {
			pkgRows.Close()
			return nil, err
		}
		pkgAssetDec = pkgAssetDec.Add(decimal.NewFromInt(stk).Mul(avg))
	}
	if err := pkgRows.Err(); err != nil {
		pkgRows.Close()
		return nil, err
	}
	pkgRows.Close()
	summary.PkgAssetValue = pkgAssetDec.Round(0).IntPart()
	summary.TotalAssetValue = summary.PackAssetValue + summary.BulkAssetValue + summary.PkgAssetValue

	// 5. Best Sellers in range.
	bsRows, err := r.db.QueryContext(ctx, `
		SELECT
			si.variant_id,
			p.name || ' ' || v.label AS full_label,
			COALESCE(SUM(si.quantity), 0) AS total_units,
			COALESCE(SUM(si.subtotal_amount), 0) AS total_rev,
			COALESCE(SUM(si.subtotal_amount - si.subtotal_cogs), 0) AS total_profit
		FROM sale_items si
		JOIN sales s ON s.id = si.sale_id
		JOIN product_variants v ON v.id = si.variant_id
		JOIN products p ON p.id = v.product_id
		WHERE s.is_void = 0 AND s.sold_at >= ? AND s.sold_at <= ?
		GROUP BY si.variant_id, full_label
		ORDER BY total_units DESC, total_rev DESC
		LIMIT 5
	`, fromTS, toTS)
	if err != nil {
		return nil, err
	}
	for bsRows.Next() {
		var item domain.BestSellerItem
		if err := bsRows.Scan(&item.VariantID, &item.Label, &item.Units, &item.Revenue, &item.Profit); err != nil {
			bsRows.Close()
			return nil, err
		}
		summary.BestSellers = append(summary.BestSellers, item)
	}
	if err := bsRows.Err(); err != nil {
		bsRows.Close()
		return nil, err
	}
	bsRows.Close()

	// 6. Low-stock Variants & Materials.
	allVariants, err := r.catalog.ListVariants(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range allVariants {
		if v.CurrentStock <= v.MinStockAlert {
			summary.LowStockVariants = append(summary.LowStockVariants, v)
		}
	}

	allMaterials, err := r.catalog.ListMaterials(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range allMaterials {
		if m.CurrentStock <= m.MinStockAlert {
			summary.LowStockMaterials = append(summary.LowStockMaterials, m)
		}
	}

	// 7. Time-series points for Omzet vs Net Profit SVG bar chart.
	series, err := r.buildTimeSeries(ctx, fromTS, toTS, fromDate, toDate, tzOffsetMinutes)
	if err != nil {
		return nil, err
	}
	summary.Series = series

	return summary, nil
}

func (r *ReportRepository) buildTimeSeries(
	ctx context.Context,
	fromTS, toTS string,
	fromDate, toDate string,
	tzOffsetMinutes int,
) ([]domain.ReportSeriesPoint, error) {
	saleRows, err := r.db.QueryContext(ctx, `
		SELECT sold_at, total_amount, gross_profit
		FROM sales
		WHERE is_void = 0 AND sold_at >= ? AND sold_at <= ?
		ORDER BY sold_at ASC
	`, fromTS, toTS)
	if err != nil {
		return nil, err
	}
	defer saleRows.Close()

	loc := time.FixedZone("ClientTZ", tzOffsetMinutes*60)

	if fromDate == toDate {
		slots := []domain.ReportSeriesPoint{
			{Label: "09:00"},
			{Label: "11:00"},
			{Label: "13:00"},
			{Label: "15:00"},
			{Label: "17:00"},
		}
		for saleRows.Next() {
			var soldAt string
			var amt, gp int64
			if err := saleRows.Scan(&soldAt, &amt, &gp); err != nil {
				return nil, err
			}
			t, err := time.Parse(time.RFC3339, soldAt)
			if err != nil {
				slots[0].Revenue += amt
				slots[0].Net += gp
				continue
			}
			hr := t.In(loc).Hour()
			idx := 0
			switch {
			case hr < 10:
				idx = 0
			case hr < 12:
				idx = 1
			case hr < 14:
				idx = 2
			case hr < 16:
				idx = 3
			default:
				idx = 4
			}
			slots[idx].Revenue += amt
			slots[idx].Net += gp
		}
		return slots, saleRows.Err()
	}

	// Multi-day view: aggregate up to last 7 dates in range.
	startD, err1 := time.Parse("2006-01-02", fromDate)
	endD, err2 := time.Parse("2006-01-02", toDate)
	dayMap := make(map[string]*domain.ReportSeriesPoint)
	order := make([]string, 0)

	if err1 == nil && err2 == nil && !endD.Before(startD) {
		days := int(endD.Sub(startD).Hours()/24) + 1
		if days > 7 {
			// Build 4-week or 5-bucket chunks evenly.
			step := (days + 4) / 5
			for i := 0; i < days; i += step {
				cur := startD.AddDate(0, 0, i)
				key := cur.Format("2006-01-02")
				lbl := cur.Format("02/01")
				pt := &domain.ReportSeriesPoint{Label: lbl}
				dayMap[key] = pt
				order = append(order, key)
			}
			for saleRows.Next() {
				var soldAt string
				var amt, gp int64
				if err := saleRows.Scan(&soldAt, &amt, &gp); err != nil {
					return nil, err
				}
				t, err := time.Parse(time.RFC3339, soldAt)
				var d time.Time
				if err == nil {
					d = t.In(loc)
				} else {
					d = startD
				}
				offset := int(d.Truncate(24*time.Hour).Sub(startD).Hours() / 24)
				if offset < 0 {
					offset = 0
				}
				bucketIdx := offset / step
				if bucketIdx >= len(order) {
					bucketIdx = len(order) - 1
				}
				key := order[bucketIdx]
				dayMap[key].Revenue += amt
				dayMap[key].Net += gp
			}
		} else {
			weekdayNames := []string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
			for d := startD; !d.After(endD); d = d.AddDate(0, 0, 1) {
				key := d.Format("2006-01-02")
				lbl := weekdayNames[d.Weekday()]
				pt := &domain.ReportSeriesPoint{Label: lbl}
				dayMap[key] = pt
				order = append(order, key)
			}
			for saleRows.Next() {
				var soldAt string
				var amt, gp int64
				if err := saleRows.Scan(&soldAt, &amt, &gp); err != nil {
					return nil, err
				}
				t, err := time.Parse(time.RFC3339, soldAt)
				key := fromDate
				if err == nil {
					key = t.In(loc).Format("2006-01-02")
				}
				if pt, ok := dayMap[key]; ok {
					pt.Revenue += amt
					pt.Net += gp
				}
			}
		}
	}

	out := make([]domain.ReportSeriesPoint, 0, len(order))
	for _, k := range order {
		out = append(out, *dayMap[k])
	}
	return out, saleRows.Err()
}
