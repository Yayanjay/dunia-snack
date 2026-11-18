package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"dunia-snack-erp/backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

var (
	ErrInvalidAdjustmentTarget = errors.New("either variant_id or bulk_lot_id must be provided, but not both")
	ErrInvalidOpnameItems      = errors.New("at least one variant count is required for stock opname")
	ErrNegativePhysicalCount   = errors.New("physical count cannot be negative")
)

type InventoryRepository struct {
	db *pgxpool.Pool
}

func NewInventoryRepository(db *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) CreateAdjustment(ctx context.Context, req *domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	if (req.VariantID == nil && req.BulkLotID == nil) || (req.VariantID != nil && req.BulkLotID != nil) {
		return nil, ErrInvalidAdjustmentTarget
	}

	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("adjustment quantity must be greater than zero")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var (
		costAmount   decimal.Decimal
		variantLabel *string
		productName  *string
	)

	if req.VariantID != nil {
		var (
			label        string
			pName        string
			currentStock int
			hppLast      decimal.Decimal
			isActive     bool
		)
		query := `
			SELECT v.label, p.name, v.current_stock, v.hpp_last, v.is_active
			FROM product_variants v
			JOIN products p ON p.id = v.product_id
			WHERE v.id = $1
			FOR UPDATE OF v
		`
		err = tx.QueryRow(ctx, query, *req.VariantID).Scan(
			&label, &pName, &currentStock, &hppLast, &isActive,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("product variant %s not found", *req.VariantID)
			}
			return nil, fmt.Errorf("failed to lock variant: %w", err)
		}

		variantLabel = &label
		productName = &pName
		qtyInt := int(req.Quantity.IntPart())

		costAmount = hppLast.Mul(req.Quantity).Round(2)

		switch req.AdjustmentType {
		case domain.AdjustmentOwnerConsumption, domain.AdjustmentWasteDamage, domain.AdjustmentAuditShrinkage:
			if currentStock < qtyInt {
				return nil, fmt.Errorf("%w for '%s': available %d, requested %d",
					ErrInsufficientStock, label, currentStock, qtyInt)
			}
			_, err = tx.Exec(ctx, `UPDATE product_variants SET current_stock = current_stock - $1, updated_at = NOW() WHERE id = $2`, qtyInt, *req.VariantID)
		case domain.AdjustmentAuditSurplus:
			_, err = tx.Exec(ctx, `UPDATE product_variants SET current_stock = current_stock + $1, updated_at = NOW() WHERE id = $2`, qtyInt, *req.VariantID)
		default:
			return nil, fmt.Errorf("invalid adjustment type: %s", req.AdjustmentType)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to update variant stock: %w", err)
		}
	} else {
		// Bulk lot adjustment
		var (
			pName          string
			remainingGrams decimal.Decimal
			costPerGram    decimal.Decimal
		)
		query := `
			SELECT p.name, l.remaining_weight_grams, l.cost_per_gram
			FROM raw_bulk_lots l
			JOIN products p ON p.id = l.product_id
			WHERE l.id = $1
			FOR UPDATE OF l
		`
		err = tx.QueryRow(ctx, query, *req.BulkLotID).Scan(&pName, &remainingGrams, &costPerGram)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("raw bulk lot %s not found", *req.BulkLotID)
			}
			return nil, fmt.Errorf("failed to lock bulk lot: %w", err)
		}

		productName = &pName
		costAmount = req.Quantity.Mul(costPerGram).Round(2)

		if remainingGrams.LessThan(req.Quantity) {
			return nil, fmt.Errorf("%w: available %s g, requested %s g",
				ErrInsufficientBulkWeight, remainingGrams.StringFixed(2), req.Quantity.StringFixed(2))
		}

		_, err = tx.Exec(ctx, `UPDATE raw_bulk_lots SET remaining_weight_grams = remaining_weight_grams - $1 WHERE id = $2`, req.Quantity, *req.BulkLotID)
		if err != nil {
			return nil, fmt.Errorf("failed to update bulk lot remaining weight: %w", err)
		}
	}

	var (
		adjID     uuid.UUID
		createdAt time.Time
	)
	insertQuery := `
		INSERT INTO stock_adjustments (
			variant_id, bulk_lot_id, adjustment_type, quantity, cost_amount, notes
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	err = tx.QueryRow(ctx, insertQuery, req.VariantID, req.BulkLotID, req.AdjustmentType, req.Quantity, costAmount, req.Notes).Scan(&adjID, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("failed to insert stock adjustment: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit adjustment transaction: %w", err)
	}

	return &domain.StockAdjustment{
		ID:             adjID,
		VariantID:      req.VariantID,
		VariantLabel:   variantLabel,
		BulkLotID:      req.BulkLotID,
		ProductName:    productName,
		AdjustmentType: req.AdjustmentType,
		Quantity:       req.Quantity,
		CostAmount:     costAmount,
		Notes:          req.Notes,
		CreatedAt:      createdAt,
	}, nil
}

func (r *InventoryRepository) ListAdjustments(ctx context.Context, page, limit int, adjType *domain.AdjustmentType) ([]domain.StockAdjustment, int, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection pool is not initialized")
	}

	offset := 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	query := `
		SELECT 
			a.id, a.variant_id, v.label AS variant_label, a.bulk_lot_id,
			COALESCE(p_var.name, p_bulk.name, '') AS product_name,
			a.adjustment_type, a.quantity, a.cost_amount, a.notes, a.created_at,
			COUNT(*) OVER() AS total_count
		FROM stock_adjustments a
		LEFT JOIN product_variants v ON v.id = a.variant_id
		LEFT JOIN products p_var ON p_var.id = v.product_id
		LEFT JOIN raw_bulk_lots l ON l.id = a.bulk_lot_id
		LEFT JOIN products p_bulk ON p_bulk.id = l.product_id
		WHERE ($1::text IS NULL OR a.adjustment_type = $1)
		ORDER BY a.created_at DESC
		LIMIT $2 OFFSET $3
	`

	var typeFilter *string
	if adjType != nil {
		str := string(*adjType)
		typeFilter = &str
	}

	rows, err := r.db.Query(ctx, query, typeFilter, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query stock adjustments: %w", err)
	}
	defer rows.Close()

	var adjustments []domain.StockAdjustment
	totalCount := 0

	for rows.Next() {
		var a domain.StockAdjustment
		var pName string
		if err := rows.Scan(
			&a.ID, &a.VariantID, &a.VariantLabel, &a.BulkLotID,
			&pName, &a.AdjustmentType, &a.Quantity, &a.CostAmount, &a.Notes, &a.CreatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan adjustment: %w", err)
		}
		if pName != "" {
			a.ProductName = &pName
		}
		adjustments = append(adjustments, a)
	}

	return adjustments, totalCount, rows.Err()
}

func (r *InventoryRepository) CreateOpname(ctx context.Context, req *domain.CreateStockOpnameRequest) (*domain.StockOpname, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	if len(req.Items) == 0 {
		return nil, ErrInvalidOpnameItems
	}

	// Canonical lock ordering: sort by variant ID
	sortedItems := make([]domain.CreateOpnameItemRequest, len(req.Items))
	copy(sortedItems, req.Items)
	sort.Slice(sortedItems, func(i, j int) bool {
		return sortedItems[i].VariantID.String() < sortedItems[j].VariantID.String()
	})

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	type opnameItemProcessed struct {
		VariantID            uuid.UUID
		VariantLabel         string
		ProductName          string
		SystemStock          int
		PhysicalCount        int
		DifferenceQty        int
		UnitCost             decimal.Decimal
		TotalDiscrepancyCost decimal.Decimal
		Notes                *string
	}

	var (
		processedItems     []opnameItemProcessed
		totalShrinkageCost decimal.Decimal
		totalSurplusCost   decimal.Decimal
	)

	for _, item := range sortedItems {
		if item.PhysicalCount < 0 {
			return nil, fmt.Errorf("%w for variant %s", ErrNegativePhysicalCount, item.VariantID)
		}

		var (
			label        string
			productName  string
			currentStock int
			hppLast      decimal.Decimal
		)
		query := `
			SELECT v.label, p.name, v.current_stock, v.hpp_last
			FROM product_variants v
			JOIN products p ON p.id = v.product_id
			WHERE v.id = $1
			FOR UPDATE OF v
		`
		err = tx.QueryRow(ctx, query, item.VariantID).Scan(
			&label, &productName, &currentStock, &hppLast,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("variant %s not found", item.VariantID)
			}
			return nil, fmt.Errorf("failed to lock variant %s: %w", item.VariantID, err)
		}

		diff := item.PhysicalCount - currentStock
		discrepancyCost := hppLast.Mul(decimal.NewFromInt(int64(diff))).Abs().Round(2)

		if diff < 0 {
			// Shrinkage (missing stock)
			missingQty := decimal.NewFromInt(int64(-diff))
			totalShrinkageCost = totalShrinkageCost.Add(discrepancyCost)

			note := fmt.Sprintf("Stock Opname: Missing %d pack(s)", -diff)
			if item.Notes != nil && *item.Notes != "" {
				note = fmt.Sprintf("%s (%s)", note, *item.Notes)
			}
			insertAdj := `
				INSERT INTO stock_adjustments (variant_id, adjustment_type, quantity, cost_amount, notes)
				VALUES ($1, 'AUDIT_SHRINKAGE', $2, $3, $4)
			`
			_, err = tx.Exec(ctx, insertAdj, item.VariantID, missingQty, discrepancyCost, note)
			if err != nil {
				return nil, fmt.Errorf("failed to record shrinkage adjustment: %w", err)
			}
		} else if diff > 0 {
			// Surplus (extra stock found)
			surplusQty := decimal.NewFromInt(int64(diff))
			totalSurplusCost = totalSurplusCost.Add(discrepancyCost)

			note := fmt.Sprintf("Stock Opname: Surplus of %d pack(s)", diff)
			if item.Notes != nil && *item.Notes != "" {
				note = fmt.Sprintf("%s (%s)", note, *item.Notes)
			}
			insertAdj := `
				INSERT INTO stock_adjustments (variant_id, adjustment_type, quantity, cost_amount, notes)
				VALUES ($1, 'AUDIT_SURPLUS', $2, $3, $4)
			`
			_, err = tx.Exec(ctx, insertAdj, item.VariantID, surplusQty, discrepancyCost, note)
			if err != nil {
				return nil, fmt.Errorf("failed to record surplus adjustment: %w", err)
			}
		}

		// Reconcile system stock to physical count
		_, err = tx.Exec(ctx, `UPDATE product_variants SET current_stock = $1, updated_at = NOW() WHERE id = $2`, item.PhysicalCount, item.VariantID)
		if err != nil {
			return nil, fmt.Errorf("failed to update variant stock: %w", err)
		}

		processedItems = append(processedItems, opnameItemProcessed{
			VariantID:            item.VariantID,
			VariantLabel:         label,
			ProductName:          productName,
			SystemStock:          currentStock,
			PhysicalCount:        item.PhysicalCount,
			DifferenceQty:        diff,
			UnitCost:             hppLast,
			TotalDiscrepancyCost: discrepancyCost,
			Notes:                item.Notes,
		})
	}

	// Insert stock_opnames
	var (
		opnameID   uuid.UUID
		opnameDate time.Time
	)
	insertOpnameQuery := `
		INSERT INTO stock_opnames (total_shrinkage_cost, total_surplus_cost, notes)
		VALUES ($1, $2, $3)
		RETURNING id, opname_date
	`
	err = tx.QueryRow(ctx, insertOpnameQuery, totalShrinkageCost, totalSurplusCost, req.Notes).Scan(&opnameID, &opnameDate)
	if err != nil {
		return nil, fmt.Errorf("failed to insert stock opname: %w", err)
	}

	var itemsResult []domain.StockOpnameItem
	for _, pit := range processedItems {
		var itID uuid.UUID
		insertItemQuery := `
			INSERT INTO stock_opname_items (
				opname_id, variant_id, system_stock, physical_count,
				difference_qty, unit_cost, total_discrepancy_cost, notes
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`
		err = tx.QueryRow(
			ctx, insertItemQuery,
			opnameID, pit.VariantID, pit.SystemStock, pit.PhysicalCount,
			pit.DifferenceQty, pit.UnitCost, pit.TotalDiscrepancyCost, pit.Notes,
		).Scan(&itID)
		if err != nil {
			return nil, fmt.Errorf("failed to insert stock opname item: %w", err)
		}

		itemsResult = append(itemsResult, domain.StockOpnameItem{
			ID:                   itID,
			OpnameID:             opnameID,
			VariantID:            pit.VariantID,
			VariantLabel:         pit.VariantLabel,
			ProductName:          pit.ProductName,
			SystemStock:          pit.SystemStock,
			PhysicalCount:        pit.PhysicalCount,
			DifferenceQty:        pit.DifferenceQty,
			UnitCost:             pit.UnitCost,
			TotalDiscrepancyCost: pit.TotalDiscrepancyCost,
			Notes:                pit.Notes,
			CreatedAt:            opnameDate,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit opname transaction: %w", err)
	}

	return &domain.StockOpname{
		ID:                 opnameID,
		OpnameDate:         opnameDate,
		TotalShrinkageCost: totalShrinkageCost,
		TotalSurplusCost:   totalSurplusCost,
		Notes:              req.Notes,
		Items:              itemsResult,
		CreatedAt:          opnameDate,
	}, nil
}

func (r *InventoryRepository) ListOpnames(ctx context.Context, page, limit int) ([]domain.StockOpname, int, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection pool is not initialized")
	}

	offset := 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	query := `
		SELECT id, opname_date, total_shrinkage_cost, total_surplus_cost, notes, created_at,
		       COUNT(*) OVER() AS total_count
		FROM stock_opnames
		ORDER BY opname_date DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query stock opnames: %w", err)
	}
	defer rows.Close()

	var opnames []domain.StockOpname
	totalCount := 0

	for rows.Next() {
		var o domain.StockOpname
		if err := rows.Scan(
			&o.ID, &o.OpnameDate, &o.TotalShrinkageCost, &o.TotalSurplusCost, &o.Notes, &o.CreatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan stock opname: %w", err)
		}
		opnames = append(opnames, o)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// Fetch items for each opname
	for i := range opnames {
		itemQuery := `
			SELECT soi.id, soi.opname_id, soi.variant_id, v.label, p.name,
			       soi.system_stock, soi.physical_count, soi.difference_qty,
			       soi.unit_cost, soi.total_discrepancy_cost, soi.notes, soi.created_at
			FROM stock_opname_items soi
			JOIN product_variants v ON v.id = soi.variant_id
			JOIN products p ON p.id = v.product_id
			WHERE soi.opname_id = $1
			ORDER BY v.label ASC
		`
		itRows, err := r.db.Query(ctx, itemQuery, opnames[i].ID)
		if err == nil {
			var items []domain.StockOpnameItem
			for itRows.Next() {
				var it domain.StockOpnameItem
				if err := itRows.Scan(
					&it.ID, &it.OpnameID, &it.VariantID, &it.VariantLabel, &it.ProductName,
					&it.SystemStock, &it.PhysicalCount, &it.DifferenceQty,
					&it.UnitCost, &it.TotalDiscrepancyCost, &it.Notes, &it.CreatedAt,
				); err == nil {
					items = append(items, it)
				}
			}
			itRows.Close()
			opnames[i].Items = items
		}
	}

	return opnames, totalCount, nil
}
