package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/google/uuid"
)

type OpnameRepository struct {
	db *sql.DB
}

func NewOpnameRepository(db *sql.DB) *OpnameRepository {
	return &OpnameRepository{db: db}
}

func (r *OpnameRepository) ExecuteOpname(ctx context.Context, req domain.CreateOpnameRequest) (*domain.StockOpname, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	type computedRow struct {
		variantID       string
		productName     string
		label           string
		systemStock     int64
		physicalCount   int64
		honestySoldQty  int64
		varianceQty     int64
		unitCost        int64
		sellingPrice    int64
		discrepancyCost int64
	}

	rows := make([]computedRow, 0, len(req.Items))
	seen := make(map[string]bool, len(req.Items))

	var totalHonestyUnits, totalHonestyRevenue, totalHonestyCOGS int64
	var totalShrinkageCost, totalSurplusCost int64
	hasSurplus := false

	for _, in := range req.Items {
		if in.PhysicalCount < 0 || in.HonestySoldQty < 0 {
			return nil, domain.ErrBadRequest("INVALID_OPNAME_QTY", "Jumlah fisik dan kejujuran tidak boleh negatif")
		}
		if seen[in.VariantID] {
			return nil, domain.ErrBadRequest("DUPLICATE_VARIANT", "Varian duplikat dalam sesi tutup meja")
		}
		seen[in.VariantID] = true

		var pName, vLabel string
		var sysStock, hppAvg, sellingPrice int64
		err = tx.QueryRowContext(ctx, `
			SELECT p.name, v.label, v.current_stock, v.hpp_avg, v.selling_price
			FROM product_variants v
			JOIN products p ON p.id = v.product_id
			WHERE v.id = ? AND v.is_active = 1
		`, in.VariantID).Scan(&pName, &vLabel, &sysStock, &hppAvg, &sellingPrice)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian opname tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}

		missing := sysStock - in.PhysicalCount
		if missing < 0 {
			missing = 0
		}
		if in.HonestySoldQty > missing {
			return nil, domain.ErrUnprocessable(
				"INVALID_HONESTY_QTY",
				"Jumlah terjual kejujuran ("+pName+" "+vLabel+") tidak boleh melebihi selisih kurang",
			)
		}

		variance := in.PhysicalCount - (sysStock - in.HonestySoldQty)
		var discCost int64
		if variance < 0 {
			discCost = (-variance) * hppAvg
			totalShrinkageCost += discCost
		} else if variance > 0 {
			hasSurplus = true
			discCost = variance * hppAvg
			totalSurplusCost += discCost
		}

		if in.HonestySoldQty > 0 {
			totalHonestyUnits += in.HonestySoldQty
			totalHonestyRevenue += in.HonestySoldQty * sellingPrice
			totalHonestyCOGS += in.HonestySoldQty * hppAvg
		}

		rows = append(rows, computedRow{
			variantID:       in.VariantID,
			productName:     pName,
			label:           vLabel,
			systemStock:     sysStock,
			physicalCount:   in.PhysicalCount,
			honestySoldQty:  in.HonestySoldQty,
			varianceQty:     variance,
			unitCost:        hppAvg,
			sellingPrice:    sellingPrice,
			discrepancyCost: discCost,
		})
	}

	notesTrim := strings.TrimSpace(req.Notes)
	if hasSurplus && notesTrim == "" {
		return nil, domain.ErrBadRequest("SURPLUS_NOTES_REQUIRED", "Catatan wajib diisi bila terdapat stok lebih (surplus)")
	}

	opnameID := uuid.NewString()
	var honestySaleID sql.NullString

	if totalHonestyUnits > 0 {
		saleID := uuid.NewString()
		honestySaleID = sql.NullString{String: saleID, Valid: true}
		saleNotes := "Rekonsiliasi Tutup Meja Kejujuran"
		if notesTrim != "" {
			saleNotes = notesTrim
		}
		grossProfit := totalHonestyRevenue - totalHonestyCOGS

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sales (id, sale_channel, payment_method, total_amount, total_cogs, gross_profit, notes, is_void)
			VALUES (?, 'HONESTY_BOX', ?, ?, ?, ?, ?, 0)
		`, saleID, req.PaymentMethod, totalHonestyRevenue, totalHonestyCOGS, grossProfit, saleNotes); err != nil {
			return nil, err
		}

		for _, row := range rows {
			if row.honestySoldQty <= 0 {
				continue
			}
			subAmt := row.honestySoldQty * row.sellingPrice
			subCOGS := row.honestySoldQty * row.unitCost
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO sale_items (id, sale_id, variant_id, quantity, unit_price, unit_cost, subtotal_amount, subtotal_cogs)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			`, uuid.NewString(), saleID, row.variantID, row.honestySoldQty, row.sellingPrice, row.unitCost, subAmt, subCOGS); err != nil {
				return nil, err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO stock_opnames (
			id, honesty_sale_id, total_honesty_revenue, total_shrinkage_cost, total_surplus_cost, notes
		) VALUES (?, ?, ?, ?, ?, ?)
	`, opnameID, honestySaleID, totalHonestyRevenue, totalShrinkageCost, totalSurplusCost, notesTrim); err != nil {
		return nil, err
	}

	for _, row := range rows {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_opname_items (
				id, opname_id, variant_id, system_stock, physical_count,
				honesty_sold_qty, variance_qty, unit_cost, discrepancy_cost
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, uuid.NewString(), opnameID, row.variantID, row.systemStock, row.physicalCount, row.honestySoldQty, row.varianceQty, row.unitCost, row.discrepancyCost); err != nil {
			return nil, err
		}

		if row.varianceQty < 0 {
			adjNotes := "Hilang saat tutup meja"
			if notesTrim != "" {
				adjNotes = notesTrim
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO stock_adjustments (
					id, variant_id, adjustment_type, quantity_change, unit_label, cost_amount, reference_id, notes
				) VALUES (?, ?, 'AUDIT_SHRINKAGE', ?, 'pack', ?, ?, ?)
			`, uuid.NewString(), row.variantID, row.varianceQty, row.discrepancyCost, opnameID, adjNotes); err != nil {
				return nil, err
			}
		} else if row.varianceQty > 0 {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO stock_adjustments (
					id, variant_id, adjustment_type, quantity_change, unit_label, cost_amount, reference_id, notes
				) VALUES (?, ?, 'AUDIT_SURPLUS', ?, 'pack', ?, ?, ?)
			`, uuid.NewString(), row.variantID, row.varianceQty, row.discrepancyCost, opnameID, notesTrim); err != nil {
				return nil, err
			}
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE product_variants
			SET current_stock = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ?
		`, row.physicalCount, row.variantID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetOpnameByID(ctx, opnameID)
}

func (r *OpnameRepository) GetOpnameByID(ctx context.Context, id string) (*domain.StockOpname, error) {
	list, err := r.listOpnamesInternal(ctx, id, 1)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, domain.ErrNotFound("OPNAME_NOT_FOUND", "Data tutup meja tidak ditemukan")
	}
	return &list[0], nil
}

func (r *OpnameRepository) ListOpnames(ctx context.Context, limit int) ([]domain.StockOpname, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return r.listOpnamesInternal(ctx, "", limit)
}

func (r *OpnameRepository) listOpnamesInternal(ctx context.Context, id string, limit int) ([]domain.StockOpname, error) {
	var rows *sql.Rows
	var err error
	if id != "" {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, opname_date, honesty_sale_id, total_honesty_revenue, total_shrinkage_cost, total_surplus_cost, notes, created_at
			FROM stock_opnames
			WHERE id = ?
		`, id)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, opname_date, honesty_sale_id, total_honesty_revenue, total_shrinkage_cost, total_surplus_cost, notes, created_at
			FROM stock_opnames
			ORDER BY created_at DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.StockOpname, 0)
	for rows.Next() {
		var op domain.StockOpname
		var saleID sql.NullString
		if err := rows.Scan(
			&op.ID, &op.OpnameDate, &saleID, &op.TotalHonestyRevenue,
			&op.TotalShrinkageCost, &op.TotalSurplusCost, &op.Notes, &op.CreatedAt,
		); err != nil {
			return nil, err
		}
		if saleID.Valid {
			op.HonestySaleID = &saleID.String
		}
		op.Items = make([]domain.StockOpnameItem, 0)
		out = append(out, op)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		itemRows, err := r.db.QueryContext(ctx, `
			SELECT
				oi.id, oi.opname_id, oi.variant_id, p.name, v.label,
				oi.system_stock, oi.physical_count, oi.honesty_sold_qty,
				oi.variance_qty, oi.unit_cost, oi.discrepancy_cost
			FROM stock_opname_items oi
			JOIN product_variants v ON v.id = oi.variant_id
			JOIN products p ON p.id = v.product_id
			WHERE oi.opname_id = ?
			ORDER BY p.name ASC, v.target_weight_grams ASC
		`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for itemRows.Next() {
			var it domain.StockOpnameItem
			if err := itemRows.Scan(
				&it.ID, &it.OpnameID, &it.VariantID, &it.ProductName, &it.VariantLabel,
				&it.SystemStock, &it.PhysicalCount, &it.HonestySoldQty,
				&it.VarianceQty, &it.UnitCost, &it.DiscrepancyCost,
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
