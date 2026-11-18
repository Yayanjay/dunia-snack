package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"dunia-snack-erp/backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

var (
	ErrBulkLotNotFound            = errors.New("bulk purchase lot not found")
	ErrInsufficientBulkWeight     = errors.New("insufficient bulk weight available")
	ErrInvalidWeightAllocation    = errors.New("waste and owner tasting cannot exceed weight used")
	ErrVariantNotFound            = errors.New("product variant not found")
	ErrVariantInactive            = errors.New("product variant is inactive")
	ErrVariantProductMismatch     = errors.New("variant does not belong to the bulk lot's product")
	ErrInsufficientPackagingStock = errors.New("insufficient packaging material stock")
	ErrNoOutputsProvided          = errors.New("at least one output variant is required")
)

type RepackingRepository struct {
	db *pgxpool.Pool
}

func NewRepackingRepository(db *pgxpool.Pool) *RepackingRepository {
	return &RepackingRepository{db: db}
}

type VariantInfo struct {
	ID                uuid.UUID
	ProductID         uuid.UUID
	Label             string
	TargetWeightGrams decimal.Decimal
	CurrentStock      int
	HPPLast           decimal.Decimal
	IsActive          bool
	Recipe            []domain.RecipeItem
}

type MaterialStockReq struct {
	MaterialID uuid.UUID
	Name       string
	UnitCost   decimal.Decimal
	Available  int
	Required   int
}

func (r *RepackingRepository) ExecuteRepackingBatch(ctx context.Context, req *domain.CreateRepackingRequest) (*domain.RepackingBatchResult, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	bulkLotID := req.GetBulkLotID()
	if bulkLotID == uuid.Nil {
		return nil, errors.New("bulk_lot_id or bulk_purchase_id is required")
	}

	if req.WeightUsedGrams.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("weight_used_grams must be greater than zero")
	}

	if req.WasteWeightGrams.LessThan(decimal.Zero) {
		req.WasteWeightGrams = decimal.Zero
	}
	if req.OwnerTastingGrams.LessThan(decimal.Zero) {
		req.OwnerTastingGrams = decimal.Zero
	}

	totalNonProduction := req.WasteWeightGrams.Add(req.OwnerTastingGrams)
	if totalNonProduction.GreaterThan(req.WeightUsedGrams) {
		return nil, fmt.Errorf("%w: waste (%s) + tasting (%s) > used (%s)",
			ErrInvalidWeightAllocation, req.WasteWeightGrams, req.OwnerTastingGrams, req.WeightUsedGrams)
	}

	if len(req.Outputs) == 0 {
		return nil, ErrNoOutputsProvided
	}

	// Canonical lock ordering: sort outputs by VariantID to prevent deadlock and validate duplicates
	seenVariants := make(map[uuid.UUID]bool)
	sortedOutputs := make([]domain.RepackingBatchOutputItemRequest, len(req.Outputs))
	copy(sortedOutputs, req.Outputs)
	for _, out := range sortedOutputs {
		if out.VariantID == uuid.Nil {
			return nil, errors.New("variant_id is required for all outputs")
		}
		if out.UnitsProduced <= 0 {
			return nil, fmt.Errorf("units_produced for variant %s must be greater than zero", out.VariantID)
		}
		if seenVariants[out.VariantID] {
			return nil, fmt.Errorf("duplicate variant_id in outputs: %s", out.VariantID)
		}
		seenVariants[out.VariantID] = true
	}
	sort.Slice(sortedOutputs, func(i, j int) bool {
		return sortedOutputs[i].VariantID.String() < sortedOutputs[j].VariantID.String()
	})

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// 1. Lock Bulk Lot FOR UPDATE
	var (
		lotProductID   uuid.UUID
		remainingGrams decimal.Decimal
		costPerGram    decimal.Decimal
	)
	lotQuery := `
		SELECT product_id, remaining_weight_grams, cost_per_gram
		FROM raw_bulk_lots
		WHERE id = $1
		FOR UPDATE
	`
	err = tx.QueryRow(ctx, lotQuery, bulkLotID).Scan(&lotProductID, &remainingGrams, &costPerGram)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBulkLotNotFound
		}
		return nil, fmt.Errorf("failed to lock bulk lot: %w", err)
	}

	if req.WeightUsedGrams.GreaterThan(remainingGrams) {
		return nil, fmt.Errorf("%w: available %s g, requested %s g",
			ErrInsufficientBulkWeight, remainingGrams.StringFixed(2), req.WeightUsedGrams.StringFixed(2))
	}

	// 2. Lock & Validate each Variant FOR UPDATE in canonical sorted order
	variantsMap := make(map[uuid.UUID]VariantInfo)
	materialUsageMap := make(map[uuid.UUID]int)
	variantTargetGramsMap := make(map[uuid.UUID]decimal.Decimal)
	totalTargetGramsAll := decimal.Zero

	for _, out := range sortedOutputs {
		var v VariantInfo
		variantQuery := `
			SELECT id, product_id, label, target_weight_grams, current_stock, hpp_last, is_active
			FROM product_variants
			WHERE id = $1
			FOR UPDATE
		`
		err = tx.QueryRow(ctx, variantQuery, out.VariantID).Scan(
			&v.ID, &v.ProductID, &v.Label, &v.TargetWeightGrams, &v.CurrentStock, &v.HPPLast, &v.IsActive,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: %s", ErrVariantNotFound, out.VariantID)
			}
			return nil, fmt.Errorf("failed to lock variant %s: %w", out.VariantID, err)
		}

		if !v.IsActive {
			return nil, fmt.Errorf("%w: %s (%s)", ErrVariantInactive, v.Label, out.VariantID)
		}
		if v.ProductID != lotProductID {
			return nil, fmt.Errorf("%w: variant %s belongs to a different product", ErrVariantProductMismatch, v.Label)
		}

		// Fetch Recipe items definition (deferred material locking to canonical order)
		recipeQuery := `
			SELECT material_id, quantity
			FROM product_recipes
			WHERE variant_id = $1
		`
		rows, err := tx.Query(ctx, recipeQuery, out.VariantID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch recipe for variant %s: %w", out.VariantID, err)
		}

		var recipeItems []domain.RecipeItem
		for rows.Next() {
			var matID uuid.UUID
			var qty int

			if err := rows.Scan(&matID, &qty); err != nil {
				rows.Close()
				return nil, fmt.Errorf("failed to scan recipe material: %w", err)
			}

			recipeItems = append(recipeItems, domain.RecipeItem{
				MaterialID: matID,
				Quantity:   qty,
			})
			materialUsageMap[matID] += qty * out.UnitsProduced
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}

		v.Recipe = recipeItems
		variantsMap[out.VariantID] = v

		targetGrams := v.TargetWeightGrams.Mul(decimal.NewFromInt(int64(out.UnitsProduced)))
		variantTargetGramsMap[out.VariantID] = targetGrams
		totalTargetGramsAll = totalTargetGramsAll.Add(targetGrams)
	}

	// 3. Lock Packaging Materials in canonical sorted order FOR UPDATE
	matIDs := make([]uuid.UUID, 0, len(materialUsageMap))
	for matID := range materialUsageMap {
		matIDs = append(matIDs, matID)
	}
	sort.Slice(matIDs, func(i, j int) bool {
		return matIDs[i].String() < matIDs[j].String()
	})

	materialsMap := make(map[uuid.UUID]*MaterialStockReq)
	for _, matID := range matIDs {
		var (
			matName  string
			unitCost decimal.Decimal
			stockQty int
		)
		matQuery := `
			SELECT name, unit_cost, stock_quantity
			FROM packaging_materials
			WHERE id = $1
			FOR UPDATE
		`
		err = tx.QueryRow(ctx, matQuery, matID).Scan(&matName, &unitCost, &stockQty)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("packaging material not found: %s", matID)
			}
			return nil, fmt.Errorf("failed to lock packaging material %s: %w", matID, err)
		}

		reqQty := materialUsageMap[matID]
		if stockQty < reqQty {
			return nil, fmt.Errorf("%w for '%s' (ID %s): available %d, required %d",
				ErrInsufficientPackagingStock, matName, matID, stockQty, reqQty)
		}

		materialsMap[matID] = &MaterialStockReq{
			MaterialID: matID,
			Name:       matName,
			UnitCost:   unitCost,
			Available:  stockQty,
			Required:   reqQty,
		}
	}

	// 4. Calculate Costs & HPP (Absorbing waste into produced packs)
	// snack_bulk_absorbed = (weight_used - owner_tasting) * cost_per_gram
	absorbedGrams := req.WeightUsedGrams.Sub(req.OwnerTastingGrams)
	totalBulkCostAbsorbed := absorbedGrams.Mul(costPerGram)
	ownerTastingCost := req.OwnerTastingGrams.Mul(costPerGram).Round(2)

	variantPkgCostMap := make(map[uuid.UUID]decimal.Decimal)
	totalPackagingCost := decimal.Zero

	for _, out := range sortedOutputs {
		v := variantsMap[out.VariantID]
		var pkgCostPerUnit decimal.Decimal
		for _, item := range v.Recipe {
			mat := materialsMap[item.MaterialID]
			pkgCostPerUnit = pkgCostPerUnit.Add(mat.UnitCost.Mul(decimal.NewFromInt(int64(item.Quantity))))
		}
		totalVariantPkgCost := pkgCostPerUnit.Mul(decimal.NewFromInt(int64(out.UnitsProduced)))
		variantPkgCostMap[out.VariantID] = totalVariantPkgCost
		totalPackagingCost = totalPackagingCost.Add(totalVariantPkgCost)
	}

	totalBatchCost := req.WeightUsedGrams.Mul(costPerGram).Add(totalPackagingCost).Round(2)

	// 5. Insert repacking_batches
	var batchID uuid.UUID
	insertBatchQuery := `
		INSERT INTO repacking_batches (
			bulk_lot_id, batch_date, weight_used_grams, waste_weight_grams,
			owner_tasting_grams, total_packaging_cost, total_batch_cost, notes
		) VALUES ($1, NOW(), $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	err = tx.QueryRow(
		ctx, insertBatchQuery,
		bulkLotID, req.WeightUsedGrams, req.WasteWeightGrams,
		req.OwnerTastingGrams, totalPackagingCost, totalBatchCost, req.Notes,
	).Scan(&batchID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert repacking batch: %w", err)
	}

	// 6. Insert repacking_outputs & Update product_variants
	var outputResults []domain.RepackingOutput

	for _, out := range sortedOutputs {
		v := variantsMap[out.VariantID]
		targetGrams := variantTargetGramsMap[out.VariantID]

		var variantBulkShare decimal.Decimal
		if totalTargetGramsAll.GreaterThan(decimal.Zero) {
			variantBulkShare = totalBulkCostAbsorbed.Mul(targetGrams).Div(totalTargetGramsAll)
		} else {
			variantBulkShare = totalBulkCostAbsorbed.Div(decimal.NewFromInt(int64(len(sortedOutputs))))
		}

		variantTotalCost := variantBulkShare.Add(variantPkgCostMap[out.VariantID])
		unitHPP := variantTotalCost.Div(decimal.NewFromInt(int64(out.UnitsProduced))).Round(2)

		var outputID uuid.UUID
		insertOutputQuery := `
			INSERT INTO repacking_outputs (batch_id, variant_id, units_produced, unit_hpp)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`
		err = tx.QueryRow(ctx, insertOutputQuery, batchID, out.VariantID, out.UnitsProduced, unitHPP).Scan(&outputID)
		if err != nil {
			return nil, fmt.Errorf("failed to insert repacking output: %w", err)
		}

		newStock := v.CurrentStock + out.UnitsProduced
		updateVariantQuery := `
			UPDATE product_variants
			SET current_stock = current_stock + $1,
			    hpp_last = $2,
			    updated_at = NOW()
			WHERE id = $3
		`
		_, err = tx.Exec(ctx, updateVariantQuery, out.UnitsProduced, unitHPP, out.VariantID)
		if err != nil {
			return nil, fmt.Errorf("failed to update variant stock & HPP: %w", err)
		}

		outputResults = append(outputResults, domain.RepackingOutput{
			ID:            outputID,
			BatchID:       batchID,
			VariantID:     out.VariantID,
			VariantLabel:  v.Label,
			UnitsProduced: out.UnitsProduced,
			UnitHPP:       unitHPP,
			NewStock:      newStock,
		})
	}

	// 7. Decrement Bulk Lot Remaining Weight
	newRemainingGrams := remainingGrams.Sub(req.WeightUsedGrams)
	updateLotQuery := `
		UPDATE raw_bulk_lots
		SET remaining_weight_grams = remaining_weight_grams - $1
		WHERE id = $2
	`
	_, err = tx.Exec(ctx, updateLotQuery, req.WeightUsedGrams, bulkLotID)
	if err != nil {
		return nil, fmt.Errorf("failed to decrement bulk lot remaining weight: %w", err)
	}

	// 8. Decrement Packaging Materials Stock in canonical sorted order
	for _, matID := range matIDs {
		matReq := materialsMap[matID]
		updateMatQuery := `
			UPDATE packaging_materials
			SET stock_quantity = stock_quantity - $1,
			    updated_at = NOW()
			WHERE id = $2
		`
		_, err = tx.Exec(ctx, updateMatQuery, matReq.Required, matID)
		if err != nil {
			return nil, fmt.Errorf("failed to decrement packaging material %s: %w", matID, err)
		}
	}

	// 9. If owner tasting > 0, insert into stock_adjustments as OWNER_CONSUMPTION prive
	if req.OwnerTastingGrams.GreaterThan(decimal.Zero) {
		tastingNote := fmt.Sprintf("Owner tasting during repacking batch %s", batchID)
		insertAdjQuery := `
			INSERT INTO stock_adjustments (
				bulk_lot_id, adjustment_type, quantity, cost_amount, notes
			) VALUES ($1, 'OWNER_CONSUMPTION', $2, $3, $4)
		`
		_, err = tx.Exec(ctx, insertAdjQuery, bulkLotID, req.OwnerTastingGrams, ownerTastingCost, tastingNote)
		if err != nil {
			return nil, fmt.Errorf("failed to record owner tasting adjustment: %w", err)
		}
	}

	// 10. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit repacking transaction: %w", err)
	}

	return &domain.RepackingBatchResult{
		BatchID:                    batchID,
		BulkLotRemainingGrams:      newRemainingGrams,
		Outputs:                    outputResults,
		OwnerTastingAdjustmentCost: ownerTastingCost,
	}, nil
}

func (r *RepackingRepository) ListBatches(ctx context.Context, page, limit int) ([]domain.RepackingBatch, int, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection pool is not initialized")
	}

	offset := 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	query := `
		SELECT 
			b.id, b.bulk_lot_id, p.name AS product_name, b.batch_date,
			b.weight_used_grams, b.waste_weight_grams, b.owner_tasting_grams,
			b.total_packaging_cost, b.total_batch_cost, b.notes, b.created_at,
			COUNT(*) OVER() AS total_count
		FROM repacking_batches b
		JOIN raw_bulk_lots l ON l.id = b.bulk_lot_id
		JOIN products p ON p.id = l.product_id
		ORDER BY b.batch_date DESC, b.created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query repacking batches: %w", err)
	}
	defer rows.Close()

	var batches []domain.RepackingBatch
	totalCount := 0

	for rows.Next() {
		var b domain.RepackingBatch
		if err := rows.Scan(
			&b.ID, &b.BulkLotID, &b.ProductName, &b.BatchDate,
			&b.WeightUsedGrams, &b.WasteWeightGrams, &b.OwnerTastingGrams,
			&b.TotalPackagingCost, &b.TotalBatchCost, &b.Notes, &b.CreatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan batch: %w", err)
		}
		batches = append(batches, b)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// Fetch outputs for each batch
	for i := range batches {
		outputsQuery := `
			SELECT o.id, o.batch_id, o.variant_id, v.label, o.units_produced, o.unit_hpp
			FROM repacking_outputs o
			JOIN product_variants v ON v.id = o.variant_id
			WHERE o.batch_id = $1
			ORDER BY v.label ASC
		`
		outRows, err := r.db.Query(ctx, outputsQuery, batches[i].ID)
		if err == nil {
			var outputs []domain.RepackingOutput
			for outRows.Next() {
				var out domain.RepackingOutput
				if err := outRows.Scan(&out.ID, &out.BatchID, &out.VariantID, &out.VariantLabel, &out.UnitsProduced, &out.UnitHPP); err == nil {
					outputs = append(outputs, out)
				}
			}
			outRows.Close()
			batches[i].Outputs = outputs
		}
	}

	return batches, totalCount, nil
}
