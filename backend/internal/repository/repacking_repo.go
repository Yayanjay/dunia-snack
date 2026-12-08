package repository

import (
	"context"
	"database/sql"
	"errors"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type RepackVariantInput struct {
	VariantID         string
	TargetWeightGrams int64
	UnitsProduced     int64
	PkgCostPerUnit    decimal.Decimal
}

type RepackComputedOutput struct {
	VariantID string
	UnitHPP   int64
}

type RepackComputation struct {
	TastingCost        int64
	TotalPackagingCost int64
	TotalBatchCost     int64
	Outputs            []RepackComputedOutput
}

type RepackCalculator func(
	weightUsed int64,
	wasteGrams int64,
	tastingGrams int64,
	costPerGram decimal.Decimal,
	outputs []RepackVariantInput,
) (*RepackComputation, error)

type WeightedAvgHPPCalc func(oldStock, oldHppAvg, unitsProduced, unitHpp int64) int64

type RepackingRepository struct {
	db *sql.DB
}

func NewRepackingRepository(db *sql.DB) *RepackingRepository {
	return &RepackingRepository{db: db}
}

func (r *RepackingRepository) ExecuteRepackingBatch(
	ctx context.Context,
	req domain.CreateRepackingRequest,
	calcFn RepackCalculator,
	avgHppFn WeightedAvgHPPCalc,
) (*domain.RepackingBatch, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var bulkProductID, bulkProductName, cpgStr string
	var remainingGrams int64
	err = tx.QueryRowContext(ctx, `
		SELECT bp.product_id, p.name, bp.remaining_weight_grams, bp.cost_per_gram
		FROM bulk_purchases bp
		JOIN products p ON p.id = bp.product_id
		WHERE bp.id = ?
	`, req.BulkPurchaseID).Scan(&bulkProductID, &bulkProductName, &remainingGrams, &cpgStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("BULK_NOT_FOUND", "Lot karung curah tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.WeightUsedGrams > remainingGrams {
		return nil, domain.ErrUnprocessable("INSUFFICIENT_BULK", "Berat dipakai melebihi sisa berat karung curah")
	}

	costPerGram, err := decimal.NewFromString(cpgStr)
	if err != nil {
		return nil, err
	}

	type variantState struct {
		id         string
		label      string
		oldStock   int64
		oldHppAvg  int64
		units      int64
		targetGram int64
	}

	variantStates := make([]variantState, 0, len(req.Outputs))
	calcInputs := make([]RepackVariantInput, 0, len(req.Outputs))
	matNeeded := make(map[string]int64)
	matNames := make(map[string]string)
	matAvail := make(map[string]int64)

	for _, out := range req.Outputs {
		var vProdID, vLabel string
		var targetWeight, oldStock, oldHppAvg int64
		var active int
		err = tx.QueryRowContext(ctx, `
			SELECT product_id, label, target_weight_grams, current_stock, hpp_avg, is_active
			FROM product_variants
			WHERE id = ?
		`, out.VariantID).Scan(&vProdID, &vLabel, &targetWeight, &oldStock, &oldHppAvg, &active)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian output tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}
		if active != 1 {
			return nil, domain.ErrUnprocessable("VARIANT_INACTIVE", "Varian "+vLabel+" sedang nonaktif")
		}
		if vProdID != bulkProductID {
			return nil, domain.ErrUnprocessable("PRODUCT_MISMATCH", "Varian "+vLabel+" tidak sesuai dengan produk karung "+bulkProductName)
		}

		// Load packaging BOM requirements for this variant.
		bomRows, err := tx.QueryContext(ctx, `
			SELECT b.material_id, m.name, m.avg_unit_cost, m.current_stock, b.quantity
			FROM variant_packaging_bom b
			JOIN packaging_materials m ON m.id = b.material_id
			WHERE b.variant_id = ? AND m.is_active = 1
		`, out.VariantID)
		if err != nil {
			return nil, err
		}

		pkgPerUnit := decimal.Zero
		for bomRows.Next() {
			var matID, matName, avgStr string
			var avail, qty int64
			if err := bomRows.Scan(&matID, &matName, &avgStr, &avail, &qty); err != nil {
				bomRows.Close()
				return nil, err
			}
			avgDec, err := decimal.NewFromString(avgStr)
			if err != nil {
				bomRows.Close()
				return nil, err
			}
			pkgPerUnit = pkgPerUnit.Add(avgDec.Mul(decimal.NewFromInt(qty)))
			matNeeded[matID] += qty * out.UnitsProduced
			matNames[matID] = matName
			matAvail[matID] = avail
		}
		if err := bomRows.Err(); err != nil {
			bomRows.Close()
			return nil, err
		}
		bomRows.Close()

		variantStates = append(variantStates, variantState{
			id:         out.VariantID,
			label:      vLabel,
			oldStock:   oldStock,
			oldHppAvg:  oldHppAvg,
			units:      out.UnitsProduced,
			targetGram: targetWeight,
		})
		calcInputs = append(calcInputs, RepackVariantInput{
			VariantID:         out.VariantID,
			TargetWeightGrams: targetWeight,
			UnitsProduced:     out.UnitsProduced,
			PkgCostPerUnit:    pkgPerUnit,
		})
	}

	// Enforce no negative packaging stock.
	for matID, need := range matNeeded {
		if matAvail[matID] < need {
			return nil, domain.ErrUnprocessable(
				"INSUFFICIENT_PACKAGING",
				"Stok bahan kemasan "+matNames[matID]+" tidak cukup",
				map[string]any{"material": matNames[matID], "needed": need, "available": matAvail[matID]},
			)
		}
	}

	comp, err := calcFn(req.WeightUsedGrams, req.WasteWeightGrams, req.OwnerTastingGrams, costPerGram, calcInputs)
	if err != nil {
		return nil, err
	}

	// Atomic decrements & batch inserts.
	if _, err := tx.ExecContext(ctx, `
		UPDATE bulk_purchases
		SET remaining_weight_grams = remaining_weight_grams - ?
		WHERE id = ? AND remaining_weight_grams >= ?
	`, req.WeightUsedGrams, req.BulkPurchaseID, req.WeightUsedGrams); err != nil {
		return nil, err
	}

	for matID, need := range matNeeded {
		if _, err := tx.ExecContext(ctx, `
			UPDATE packaging_materials
			SET current_stock = current_stock - ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ? AND current_stock >= ?
		`, need, matID, need); err != nil {
			return nil, err
		}
	}

	batchID := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO repacking_batches (
			id, bulk_purchase_id, weight_used_grams, waste_weight_grams,
			owner_tasting_grams, total_packaging_cost, total_batch_cost, notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		batchID, req.BulkPurchaseID, req.WeightUsedGrams, req.WasteWeightGrams,
		req.OwnerTastingGrams, comp.TotalPackagingCost, comp.TotalBatchCost, req.Notes,
	); err != nil {
		return nil, err
	}

	unitHppMap := make(map[string]int64, len(comp.Outputs))
	for _, co := range comp.Outputs {
		unitHppMap[co.VariantID] = co.UnitHPP
	}

	for _, vs := range variantStates {
		unitHpp := unitHppMap[vs.id]
		newAvg := avgHppFn(vs.oldStock, vs.oldHppAvg, vs.units, unitHpp)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO repacking_outputs (id, batch_id, variant_id, units_produced, unit_hpp)
			VALUES (?, ?, ?, ?, ?)
		`, uuid.NewString(), batchID, vs.id, vs.units, unitHpp); err != nil {
			return nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE product_variants
			SET current_stock = current_stock + ?, hpp_avg = ?, hpp_last = ?,
			    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			WHERE id = ?
		`, vs.units, newAvg, unitHpp, vs.id); err != nil {
			return nil, err
		}
	}

	if req.OwnerTastingGrams > 0 {
		tastingNotes := "Icip owner saat repacking"
		if req.Notes != "" {
			tastingNotes = "Icip repacking: " + req.Notes
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_adjustments (
				id, bulk_purchase_id, adjustment_type, quantity_change, unit_label,
				cost_amount, reference_id, notes
			) VALUES (?, ?, 'OWNER_CONSUMPTION', ?, 'gram', ?, ?, ?)
		`, uuid.NewString(), req.BulkPurchaseID, -req.OwnerTastingGrams, comp.TastingCost, batchID, tastingNotes); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetBatchByID(ctx, batchID)
}

func (r *RepackingRepository) GetBatchByID(ctx context.Context, id string) (*domain.RepackingBatch, error) {
	batches, err := r.listBatchesWithLimit(ctx, id, 1)
	if err != nil {
		return nil, err
	}
	if len(batches) == 0 {
		return nil, domain.ErrNotFound("REPACK_NOT_FOUND", "Riwayat repacking tidak ditemukan")
	}
	return &batches[0], nil
}

func (r *RepackingRepository) ListRepackingBatches(ctx context.Context, limit int) ([]domain.RepackingBatch, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return r.listBatchesWithLimit(ctx, "", limit)
}

func (r *RepackingRepository) listBatchesWithLimit(ctx context.Context, batchID string, limit int) ([]domain.RepackingBatch, error) {
	var rows *sql.Rows
	var err error
	if batchID != "" {
		rows, err = r.db.QueryContext(ctx, `
			SELECT
				rb.id, rb.bulk_purchase_id, p.name, rb.batch_at,
				rb.weight_used_grams, rb.waste_weight_grams, rb.owner_tasting_grams,
				rb.total_packaging_cost, rb.total_batch_cost, rb.notes, rb.created_at
			FROM repacking_batches rb
			JOIN bulk_purchases bp ON bp.id = rb.bulk_purchase_id
			JOIN products p ON p.id = bp.product_id
			WHERE rb.id = ?
		`, batchID)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT
				rb.id, rb.bulk_purchase_id, p.name, rb.batch_at,
				rb.weight_used_grams, rb.waste_weight_grams, rb.owner_tasting_grams,
				rb.total_packaging_cost, rb.total_batch_cost, rb.notes, rb.created_at
			FROM repacking_batches rb
			JOIN bulk_purchases bp ON bp.id = rb.bulk_purchase_id
			JOIN products p ON p.id = bp.product_id
			ORDER BY rb.created_at DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	batches := make([]domain.RepackingBatch, 0)
	byID := make(map[string]int)
	for rows.Next() {
		var b domain.RepackingBatch
		if err := rows.Scan(
			&b.ID, &b.BulkPurchaseID, &b.ProductName, &b.BatchAt,
			&b.WeightUsedGrams, &b.WasteWeightGrams, &b.OwnerTastingGrams,
			&b.TotalPackagingCost, &b.TotalBatchCost, &b.Notes, &b.CreatedAt,
		); err != nil {
			return nil, err
		}
		b.Outputs = make([]domain.RepackingOutput, 0)
		byID[b.ID] = len(batches)
		batches = append(batches, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range batches {
		outRows, err := r.db.QueryContext(ctx, `
			SELECT ro.id, ro.batch_id, ro.variant_id, v.label, ro.units_produced, ro.unit_hpp
			FROM repacking_outputs ro
			JOIN product_variants v ON v.id = ro.variant_id
			WHERE ro.batch_id = ?
			ORDER BY v.target_weight_grams ASC
		`, batches[i].ID)
		if err != nil {
			return nil, err
		}
		for outRows.Next() {
			var o domain.RepackingOutput
			if err := outRows.Scan(&o.ID, &o.BatchID, &o.VariantID, &o.VariantLabel, &o.UnitsProduced, &o.UnitHPP); err != nil {
				outRows.Close()
				return nil, err
			}
			batches[i].Outputs = append(batches[i].Outputs, o)
		}
		if err := outRows.Err(); err != nil {
			outRows.Close()
			return nil, err
		}
		outRows.Close()
	}

	return batches, nil
}
