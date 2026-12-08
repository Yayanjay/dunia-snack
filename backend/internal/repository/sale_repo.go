package repository

import (
	"context"
	"database/sql"
	"errors"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/google/uuid"
)

type SaleRepository struct {
	db *sql.DB
}

func NewSaleRepository(db *sql.DB) *SaleRepository {
	return &SaleRepository{db: db}
}

func (r *SaleRepository) CreateSale(ctx context.Context, req domain.CreateSaleRequest) (*domain.Sale, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Idempotent replay check before touching inventory.
	if req.IdempotencyKey != "" {
		var existingID string
		err = tx.QueryRowContext(ctx, `SELECT id FROM sales WHERE idempotency_key = ?`, req.IdempotencyKey).Scan(&existingID)
		if err == nil && existingID != "" {
			tx.Rollback()
			return r.GetSaleByID(ctx, existingID)
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	type resolvedItem struct {
		variantID      string
		qty            int64
		unitPrice      int64
		unitCost       int64
		subtotalAmount int64
		subtotalCOGS   int64
	}

	resolved := make([]resolvedItem, 0, len(req.Items))
	var totalAmount, totalCOGS int64

	for _, it := range req.Items {
		var label string
		var price, hppAvg, stock int64
		var active int
		err = tx.QueryRowContext(ctx, `
			SELECT label, selling_price, hpp_avg, current_stock, is_active
			FROM product_variants
			WHERE id = ?
		`, it.VariantID).Scan(&label, &price, &hppAvg, &stock, &active)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian snack tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}
		if active != 1 {
			return nil, domain.ErrUnprocessable("VARIANT_INACTIVE", "Varian "+label+" sedang tidak aktif")
		}
		if stock < it.Quantity {
			return nil, domain.ErrUnprocessable("INSUFFICIENT_STOCK", "Stok "+label+" tidak mencukupi", map[string]any{
				"variant_id": it.VariantID,
				"available":  stock,
				"requested":  it.Quantity,
			})
		}

		subAmt := price * it.Quantity
		subCOGS := hppAvg * it.Quantity
		totalAmount += subAmt
		totalCOGS += subCOGS

		resolved = append(resolved, resolvedItem{
			variantID:      it.VariantID,
			qty:            it.Quantity,
			unitPrice:      price,
			unitCost:       hppAvg,
			subtotalAmount: subAmt,
			subtotalCOGS:   subCOGS,
		})
	}

	for _, ri := range resolved {
		res, err := tx.ExecContext(ctx, `
			UPDATE product_variants
			SET current_stock = current_stock - ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ? AND current_stock >= ?
		`, ri.qty, ri.variantID, ri.qty)
		if err != nil {
			return nil, err
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			return nil, domain.ErrConflict("CONCURRENT_STOCK_CONFLICT", "Stok berubah bersamaan, coba ulangi")
		}
	}

	saleID := uuid.NewString()
	var idemArg sql.NullString
	if req.IdempotencyKey != "" {
		idemArg = sql.NullString{String: req.IdempotencyKey, Valid: true}
	}
	grossProfit := totalAmount - totalCOGS

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sales (
			id, sale_channel, payment_method, total_amount, total_cogs, gross_profit, notes, is_void, idempotency_key
		) VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?)
	`, saleID, req.SaleChannel, req.PaymentMethod, totalAmount, totalCOGS, grossProfit, req.Notes, idemArg); err != nil {
		return nil, err
	}

	for _, ri := range resolved {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sale_items (id, sale_id, variant_id, quantity, unit_price, unit_cost, subtotal_amount, subtotal_cogs)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, uuid.NewString(), saleID, ri.variantID, ri.qty, ri.unitPrice, ri.unitCost, ri.subtotalAmount, ri.subtotalCOGS); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetSaleByID(ctx, saleID)
}

func (r *SaleRepository) VoidSale(ctx context.Context, saleID string, reason string) (*domain.Sale, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var isVoid int
	err = tx.QueryRowContext(ctx, `SELECT is_void FROM sales WHERE id = ?`, saleID).Scan(&isVoid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("SALE_NOT_FOUND", "Transaksi penjualan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	if isVoid == 1 {
		return nil, domain.ErrConflict("ALREADY_VOIDED", "Transaksi ini sudah dibatalkan (VOID)")
	}

	itemRows, err := tx.QueryContext(ctx, `
		SELECT variant_id, quantity, subtotal_cogs
		FROM sale_items
		WHERE sale_id = ?
	`, saleID)
	if err != nil {
		return nil, err
	}

	type voidItem struct {
		variantID    string
		qty          int64
		subtotalCOGS int64
	}
	var items []voidItem
	for itemRows.Next() {
		var vi voidItem
		if err := itemRows.Scan(&vi.variantID, &vi.qty, &vi.subtotalCOGS); err != nil {
			itemRows.Close()
			return nil, err
		}
		items = append(items, vi)
	}
	if err := itemRows.Err(); err != nil {
		itemRows.Close()
		return nil, err
	}
	itemRows.Close()

	if _, err := tx.ExecContext(ctx, `
		UPDATE sales
		SET is_void = 1, voided_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now'), void_reason = ?
		WHERE id = ?
	`, reason, saleID); err != nil {
		return nil, err
	}

	for _, vi := range items {
		if _, err := tx.ExecContext(ctx, `
			UPDATE product_variants
			SET current_stock = current_stock + ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ?
		`, vi.qty, vi.variantID); err != nil {
			return nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_adjustments (
				id, variant_id, adjustment_type, quantity_change, unit_label, cost_amount, reference_id, notes
			) VALUES (?, ?, 'SALE_VOID', ?, 'pack', ?, ?, ?)
		`, uuid.NewString(), vi.variantID, vi.qty, vi.subtotalCOGS, saleID, reason); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSaleByID(ctx, saleID)
}

func (r *SaleRepository) GetSaleByID(ctx context.Context, id string) (*domain.Sale, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, sold_at, sale_channel, payment_method, total_amount, total_cogs, gross_profit,
		       notes, is_void, voided_at, void_reason, idempotency_key, created_at
		FROM sales
		WHERE id = ?
	`, id)
	if err != nil {
		return nil, err
	}
	sales, err := r.hydrateSales(ctx, rows)
	if err != nil {
		return nil, err
	}
	if len(sales) == 0 {
		return nil, domain.ErrNotFound("SALE_NOT_FOUND", "Transaksi penjualan tidak ditemukan")
	}
	return &sales[0], nil
}

func (r *SaleRepository) ListSales(ctx context.Context, fromTS, toTS string, limit int) ([]domain.Sale, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if fromTS != "" && toTS != "" {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, sold_at, sale_channel, payment_method, total_amount, total_cogs, gross_profit,
			       notes, is_void, voided_at, void_reason, idempotency_key, created_at
			FROM sales
			WHERE sold_at >= ? AND sold_at <= ?
			ORDER BY sold_at DESC, created_at DESC
			LIMIT ?
		`, fromTS, toTS, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, sold_at, sale_channel, payment_method, total_amount, total_cogs, gross_profit,
			       notes, is_void, voided_at, void_reason, idempotency_key, created_at
			FROM sales
			ORDER BY sold_at DESC, created_at DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	return r.hydrateSales(ctx, rows)
}

func (r *SaleRepository) hydrateSales(ctx context.Context, rows *sql.Rows) ([]domain.Sale, error) {
	defer rows.Close()
	out := make([]domain.Sale, 0)
	for rows.Next() {
		var s domain.Sale
		var isVoidInt int
		var voidedAt, voidReason, idemKey sql.NullString
		if err := rows.Scan(
			&s.ID, &s.SoldAt, &s.SaleChannel, &s.PaymentMethod, &s.TotalAmount, &s.TotalCOGS, &s.GrossProfit,
			&s.Notes, &isVoidInt, &voidedAt, &voidReason, &idemKey, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		s.IsVoid = isVoidInt == 1
		if voidedAt.Valid {
			s.VoidedAt = &voidedAt.String
		}
		if voidReason.Valid {
			s.VoidReason = &voidReason.String
		}
		if idemKey.Valid {
			s.IdempotencyKey = &idemKey.String
		}
		s.Items = make([]domain.SaleItem, 0)
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		itemRows, err := r.db.QueryContext(ctx, `
			SELECT si.id, si.sale_id, si.variant_id, p.name, v.label, si.quantity, si.unit_price, si.unit_cost,
			       si.subtotal_amount, si.subtotal_cogs
			FROM sale_items si
			JOIN product_variants v ON v.id = si.variant_id
			JOIN products p ON p.id = v.product_id
			WHERE si.sale_id = ?
			ORDER BY p.name ASC, v.target_weight_grams ASC
		`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for itemRows.Next() {
			var it domain.SaleItem
			if err := itemRows.Scan(
				&it.ID, &it.SaleID, &it.VariantID, &it.ProductName, &it.VariantLabel,
				&it.Quantity, &it.UnitPrice, &it.UnitCost, &it.SubtotalAmount, &it.SubtotalCOGS,
			); err != nil {
				itemRows.Close()
				return nil, err
			}
			out[i].Items = append(out[i].Items, it)
		}
		if err := itemRows.Err(); err != nil {
			itemRows.Close()
			return nil, err
		}
		itemRows.Close()
	}

	return out, nil
}

func (r *SaleRepository) CreateQuickAdjustment(ctx context.Context, req domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var pName, vLabel string
	var hppAvg, stock int64
	var active int
	err = tx.QueryRowContext(ctx, `
		SELECT p.name, v.label, v.hpp_avg, v.current_stock, v.is_active
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.id = ?
	`, req.VariantID).Scan(&pName, &vLabel, &hppAvg, &stock, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	if active != 1 {
		return nil, domain.ErrUnprocessable("VARIANT_INACTIVE", "Varian sedang nonaktif")
	}
	if stock < req.Quantity {
		return nil, domain.ErrUnprocessable("INSUFFICIENT_STOCK", "Stok "+pName+" "+vLabel+" tidak mencukupi")
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE product_variants
		SET current_stock = current_stock - ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND current_stock >= ?
	`, req.Quantity, req.VariantID, req.Quantity); err != nil {
		return nil, err
	}

	adjID := uuid.NewString()
	costAmt := req.Quantity * hppAvg
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO stock_adjustments (
			id, variant_id, adjustment_type, quantity_change, unit_label, cost_amount, notes
		) VALUES (?, ?, ?, ?, 'pack', ?, ?)
	`, adjID, req.VariantID, req.AdjustmentType, -req.Quantity, costAmt, req.Notes); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetAdjustmentByID(ctx, adjID)
}

func (r *SaleRepository) GetAdjustmentByID(ctx context.Context, id string) (*domain.StockAdjustment, error) {
	adjs, err := r.listAdjustmentsInternal(ctx, id, 1)
	if err != nil {
		return nil, err
	}
	if len(adjs) == 0 {
		return nil, domain.ErrNotFound("ADJUSTMENT_NOT_FOUND", "Catatan penyesuaian tidak ditemukan")
	}
	return &adjs[0], nil
}

func (r *SaleRepository) ListAdjustments(ctx context.Context, limit int) ([]domain.StockAdjustment, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return r.listAdjustmentsInternal(ctx, "", limit)
}

func (r *SaleRepository) listAdjustmentsInternal(ctx context.Context, id string, limit int) ([]domain.StockAdjustment, error) {
	var rows *sql.Rows
	var err error
	baseSelect := `
		SELECT
			sa.id, sa.variant_id, sa.bulk_purchase_id,
			COALESCE(p.name || ' — ' || v.label, bp_prod.name || ' (Karung)', 'Penyesuaian') AS label,
			sa.adjustment_type, sa.quantity_change, sa.unit_label, sa.cost_amount, sa.reference_id, sa.notes, sa.created_at
		FROM stock_adjustments sa
		LEFT JOIN product_variants v ON v.id = sa.variant_id
		LEFT JOIN products p ON p.id = v.product_id
		LEFT JOIN bulk_purchases bp ON bp.id = sa.bulk_purchase_id
		LEFT JOIN products bp_prod ON bp_prod.id = bp.product_id
	`
	if id != "" {
		rows, err = r.db.QueryContext(ctx, baseSelect+` WHERE sa.id = ?`, id)
	} else {
		rows, err = r.db.QueryContext(ctx, baseSelect+` ORDER BY sa.created_at DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.StockAdjustment, 0)
	for rows.Next() {
		var a domain.StockAdjustment
		var vid, bid, ref sql.NullString
		if err := rows.Scan(
			&a.ID, &vid, &bid, &a.Label, &a.AdjustmentType,
			&a.QuantityChange, &a.UnitLabel, &a.CostAmount, &ref, &a.Notes, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		if vid.Valid {
			a.VariantID = &vid.String
		}
		if bid.Valid {
			a.BulkPurchaseID = &bid.String
		}
		if ref.Valid {
			a.ReferenceID = &ref.String
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
