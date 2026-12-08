package repository

import (
	"context"
	"database/sql"
	"errors"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ProcurementRepository struct {
	db *sql.DB
}

func NewProcurementRepository(db *sql.DB) *ProcurementRepository {
	return &ProcurementRepository{db: db}
}

func (r *ProcurementRepository) CreateBulkPurchase(
	ctx context.Context,
	req domain.CreateBulkPurchaseRequest,
	grossWeight int64,
	totalCost int64,
	costPerGram decimal.Decimal,
) (*domain.BulkPurchase, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var pExists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM products WHERE id = ? AND is_active = 1`, req.ProductID).Scan(&pExists); err != nil {
		return nil, err
	}
	if pExists == 0 {
		return nil, domain.ErrNotFound("PRODUCT_NOT_FOUND", "Produk snack tidak ditemukan")
	}

	id := uuid.NewString()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO bulk_purchases (
			id, product_id, purchase_date, pack_weight_grams, pack_qty,
			unit_pack_price, shipping_cost, gross_weight_grams, remaining_weight_grams,
			total_cost, cost_per_gram, vendor_notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		id, req.ProductID, req.PurchaseDate, req.PackWeightGrams, req.PackQty,
		req.UnitPackPrice, req.ShippingCost, grossWeight, grossWeight,
		totalCost, costPerGram.StringFixed(6), req.VendorNotes,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetBulkPurchaseByID(ctx, id)
}

func (r *ProcurementRepository) GetBulkPurchaseByID(ctx context.Context, id string) (*domain.BulkPurchase, error) {
	var b domain.BulkPurchase
	var cpgStr string
	err := r.db.QueryRowContext(ctx, `
		SELECT
			bp.id, bp.product_id, p.name, bp.purchase_date,
			bp.pack_weight_grams, bp.pack_qty, bp.unit_pack_price, bp.shipping_cost,
			bp.gross_weight_grams, bp.remaining_weight_grams, bp.total_cost, bp.cost_per_gram,
			bp.vendor_notes, bp.created_at
		FROM bulk_purchases bp
		JOIN products p ON p.id = bp.product_id
		WHERE bp.id = ?
	`, id).Scan(
		&b.ID, &b.ProductID, &b.ProductName, &b.PurchaseDate,
		&b.PackWeightGrams, &b.PackQty, &b.UnitPackPrice, &b.ShippingCost,
		&b.GrossWeightGrams, &b.RemainingWeightGrams, &b.TotalCost, &cpgStr,
		&b.VendorNotes, &b.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("BULK_NOT_FOUND", "Lot kulakan karung tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	dec, err := decimal.NewFromString(cpgStr)
	if err != nil {
		return nil, err
	}
	b.CostPerGram = dec
	return &b, nil
}

func (r *ProcurementRepository) ListBulkPurchases(ctx context.Context, onlyActive bool) ([]domain.BulkPurchase, error) {
	query := `
		SELECT
			bp.id, bp.product_id, p.name, bp.purchase_date,
			bp.pack_weight_grams, bp.pack_qty, bp.unit_pack_price, bp.shipping_cost,
			bp.gross_weight_grams, bp.remaining_weight_grams, bp.total_cost, bp.cost_per_gram,
			bp.vendor_notes, bp.created_at
		FROM bulk_purchases bp
		JOIN products p ON p.id = bp.product_id
		ORDER BY bp.created_at DESC
	`
	if onlyActive {
		query = `
			SELECT
				bp.id, bp.product_id, p.name, bp.purchase_date,
				bp.pack_weight_grams, bp.pack_qty, bp.unit_pack_price, bp.shipping_cost,
				bp.gross_weight_grams, bp.remaining_weight_grams, bp.total_cost, bp.cost_per_gram,
				bp.vendor_notes, bp.created_at
			FROM bulk_purchases bp
			JOIN products p ON p.id = bp.product_id
			WHERE bp.remaining_weight_grams > 0
			ORDER BY bp.created_at DESC
		`
	}

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.BulkPurchase, 0)
	for rows.Next() {
		var b domain.BulkPurchase
		var cpgStr string
		if err := rows.Scan(
			&b.ID, &b.ProductID, &b.ProductName, &b.PurchaseDate,
			&b.PackWeightGrams, &b.PackQty, &b.UnitPackPrice, &b.ShippingCost,
			&b.GrossWeightGrams, &b.RemainingWeightGrams, &b.TotalCost, &cpgStr,
			&b.VendorNotes, &b.CreatedAt,
		); err != nil {
			return nil, err
		}
		dec, err := decimal.NewFromString(cpgStr)
		if err != nil {
			return nil, err
		}
		b.CostPerGram = dec
		out = append(out, b)
	}
	return out, rows.Err()
}

type PkgAvgCalculator func(oldStock int64, oldAvg decimal.Decimal, qtyAdded, totalCost int64) (int64, decimal.Decimal, decimal.Decimal, error)

func (r *ProcurementRepository) CreatePackagingPurchase(
	ctx context.Context,
	req domain.CreatePackagingPurchaseRequest,
	calcFn PkgAvgCalculator,
) (*domain.PackagingPurchase, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var oldStock int64
	var oldAvgStr string
	err = tx.QueryRowContext(ctx, `
		SELECT current_stock, avg_unit_cost
		FROM packaging_materials
		WHERE id = ? AND is_active = 1
	`, req.MaterialID).Scan(&oldStock, &oldAvgStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("MATERIAL_NOT_FOUND", "Bahan kemasan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	oldAvg, err := decimal.NewFromString(oldAvgStr)
	if err != nil {
		return nil, err
	}

	newStock, unitCost, newAvg, err := calcFn(oldStock, oldAvg, req.QuantityAdded, req.TotalCost)
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE packaging_materials
		SET current_stock = ?, avg_unit_cost = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, newStock, newAvg.StringFixed(2), req.MaterialID); err != nil {
		return nil, err
	}

	id := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO packaging_purchases (id, material_id, purchase_date, quantity_added, total_cost, unit_cost, vendor_notes)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, req.MaterialID, req.PurchaseDate, req.QuantityAdded, req.TotalCost, unitCost.StringFixed(2), req.VendorNotes); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	var pp domain.PackagingPurchase
	var unitStr string
	err = r.db.QueryRowContext(ctx, `
		SELECT pp.id, pp.material_id, m.name, pp.purchase_date, pp.quantity_added, pp.total_cost, pp.unit_cost, pp.vendor_notes, pp.created_at
		FROM packaging_purchases pp
		JOIN packaging_materials m ON m.id = pp.material_id
		WHERE pp.id = ?
	`, id).Scan(&pp.ID, &pp.MaterialID, &pp.MaterialName, &pp.PurchaseDate, &pp.QuantityAdded, &pp.TotalCost, &unitStr, &pp.VendorNotes, &pp.CreatedAt)
	if err != nil {
		return nil, err
	}
	dec, err := decimal.NewFromString(unitStr)
	if err != nil {
		return nil, err
	}
	pp.UnitCost = dec
	return &pp, nil
}

func (r *ProcurementRepository) ListPackagingPurchases(ctx context.Context) ([]domain.PackagingPurchase, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pp.id, pp.material_id, m.name, pp.purchase_date, pp.quantity_added, pp.total_cost, pp.unit_cost, pp.vendor_notes, pp.created_at
		FROM packaging_purchases pp
		JOIN packaging_materials m ON m.id = pp.material_id
		ORDER BY pp.created_at DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.PackagingPurchase, 0)
	for rows.Next() {
		var pp domain.PackagingPurchase
		var unitStr string
		if err := rows.Scan(&pp.ID, &pp.MaterialID, &pp.MaterialName, &pp.PurchaseDate, &pp.QuantityAdded, &pp.TotalCost, &unitStr, &pp.VendorNotes, &pp.CreatedAt); err != nil {
			return nil, err
		}
		dec, err := decimal.NewFromString(unitStr)
		if err != nil {
			return nil, err
		}
		pp.UnitCost = dec
		out = append(out, pp)
	}
	return out, rows.Err()
}
