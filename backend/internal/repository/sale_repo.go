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
	ErrInsufficientStock       = errors.New("insufficient stock for variant")
	ErrSaleNotFound            = errors.New("sale transaction not found")
	ErrSaleAlreadyVoid         = errors.New("sale transaction has already been voided")
	ErrVoidNotAllowedPastDay   = errors.New("only transactions from the current calendar day can be voided")
	ErrNoSaleItems             = errors.New("at least one sale item is required")
	ErrInvalidPaymentMethod    = errors.New("payment method must be CASH, QRIS, or TRANSFER")
)

type SaleRepository struct {
	db *pgxpool.Pool
}

func NewSaleRepository(db *pgxpool.Pool) *SaleRepository {
	return &SaleRepository{db: db}
}

type lockedVariantForSale struct {
	ID           uuid.UUID
	Label        string
	ProductName  string
	SellingPrice decimal.Decimal
	CurrentStock int
	HPPLast      decimal.Decimal
	IsActive     bool
	QuantityReq  int
}

func (r *SaleRepository) CreateSale(ctx context.Context, req *domain.CreateSaleRequest) (*domain.SalesTransaction, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	if len(req.Items) == 0 {
		return nil, ErrNoSaleItems
	}

	switch req.PaymentMethod {
	case domain.PaymentMethodCash, domain.PaymentMethodQRIS, domain.PaymentMethodTransfer:
		// Valid
	default:
		return nil, fmt.Errorf("%w: got %s", ErrInvalidPaymentMethod, req.PaymentMethod)
	}

	// 1. Idempotency Check (if key provided)
	if req.IdempotencyKey != nil && *req.IdempotencyKey != "" {
		existing, err := r.GetSaleByIdempotencyKey(ctx, *req.IdempotencyKey)
		if err == nil && existing != nil {
			return existing, nil
		}
	}

	// 2. Consolidate and sort items by VariantID to enforce canonical lock ordering
	qtyByVariant := make(map[uuid.UUID]int)
	for _, item := range req.Items {
		if item.VariantID == uuid.Nil {
			return nil, errors.New("variant_id is required")
		}
		if item.Quantity <= 0 {
			return nil, errors.New("item quantity must be greater than zero")
		}
		qtyByVariant[item.VariantID] += item.Quantity
	}

	sortedVariantIDs := make([]uuid.UUID, 0, len(qtyByVariant))
	for id := range qtyByVariant {
		sortedVariantIDs = append(sortedVariantIDs, id)
	}
	sort.Slice(sortedVariantIDs, func(i, j int) bool {
		return sortedVariantIDs[i].String() < sortedVariantIDs[j].String()
	})

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// 3. Lock variants FOR UPDATE in sorted order and verify stock
	lockedVariants := make(map[uuid.UUID]*lockedVariantForSale)
	totalAmount := decimal.Zero
	totalCOGS := decimal.Zero

	for _, variantID := range sortedVariantIDs {
		reqQty := qtyByVariant[variantID]
		var lv lockedVariantForSale
		lv.QuantityReq = reqQty

		query := `
			SELECT v.id, v.label, p.name, v.selling_price, v.current_stock, v.hpp_last, v.is_active
			FROM product_variants v
			JOIN products p ON p.id = v.product_id
			WHERE v.id = $1
			FOR UPDATE OF v
		`
		err = tx.QueryRow(ctx, query, variantID).Scan(
			&lv.ID, &lv.Label, &lv.ProductName, &lv.SellingPrice,
			&lv.CurrentStock, &lv.HPPLast, &lv.IsActive,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("product variant %s not found", variantID)
			}
			return nil, fmt.Errorf("failed to lock variant %s: %w", variantID, err)
		}

		if !lv.IsActive {
			return nil, fmt.Errorf("product variant '%s' is inactive", lv.Label)
		}

		if lv.CurrentStock < reqQty {
			return nil, fmt.Errorf("%w '%s': available %d, requested %d",
				ErrInsufficientStock, lv.Label, lv.CurrentStock, reqQty)
		}

		subAmount := lv.SellingPrice.Mul(decimal.NewFromInt(int64(reqQty)))
		subCOGS := lv.HPPLast.Mul(decimal.NewFromInt(int64(reqQty)))

		totalAmount = totalAmount.Add(subAmount)
		totalCOGS = totalCOGS.Add(subCOGS)

		lockedVariants[variantID] = &lv
	}

	// 4. Insert sales_transactions
	var (
		saleID   uuid.UUID
		saleTime time.Time
	)
	insertSaleQuery := `
		INSERT INTO sales_transactions (
			total_amount, total_cogs, payment_method, notes, idempotency_key
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, sale_time
	`
	err = tx.QueryRow(
		ctx, insertSaleQuery,
		totalAmount, totalCOGS, req.PaymentMethod, req.Notes, req.IdempotencyKey,
	).Scan(&saleID, &saleTime)
	if err != nil {
		return nil, fmt.Errorf("failed to insert sale transaction: %w", err)
	}

	// 5. Insert sales_items and decrement product_variants stock
	var itemsResult []domain.SalesItem

	for _, variantID := range sortedVariantIDs {
		lv := lockedVariants[variantID]
		qty := lv.QuantityReq
		subAmount := lv.SellingPrice.Mul(decimal.NewFromInt(int64(qty)))
		subCOGS := lv.HPPLast.Mul(decimal.NewFromInt(int64(qty)))

		var itemID uuid.UUID
		insertItemQuery := `
			INSERT INTO sales_items (
				sale_id, variant_id, quantity, unit_price, unit_cogs,
				subtotal_amount, subtotal_cogs
			) VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`
		err = tx.QueryRow(
			ctx, insertItemQuery,
			saleID, variantID, qty, lv.SellingPrice, lv.HPPLast,
			subAmount, subCOGS,
		).Scan(&itemID)
		if err != nil {
			return nil, fmt.Errorf("failed to insert sale item for variant %s: %w", variantID, err)
		}

		// Decrement stock
		updateStockQuery := `
			UPDATE product_variants
			SET current_stock = current_stock - $1,
			    updated_at = NOW()
			WHERE id = $2
		`
		_, err = tx.Exec(ctx, updateStockQuery, qty, variantID)
		if err != nil {
			return nil, fmt.Errorf("failed to decrement stock for variant %s: %w", variantID, err)
		}

		itemsResult = append(itemsResult, domain.SalesItem{
			ID:             itemID,
			SaleID:         saleID,
			VariantID:      variantID,
			VariantLabel:   lv.Label,
			ProductName:    lv.ProductName,
			Quantity:       qty,
			UnitPrice:      lv.SellingPrice,
			UnitCOGS:       lv.HPPLast,
			SubtotalAmount: subAmount,
			SubtotalCOGS:   subCOGS,
			CreatedAt:      saleTime,
		})
	}

	// 6. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit sale transaction: %w", err)
	}

	return &domain.SalesTransaction{
		ID:             saleID,
		SaleTime:       saleTime,
		TotalAmount:    totalAmount,
		TotalCOGS:      totalCOGS,
		PaymentMethod:  req.PaymentMethod,
		Notes:          req.Notes,
		IsVoid:         false,
		IdempotencyKey: req.IdempotencyKey,
		Items:          itemsResult,
		CreatedAt:      saleTime,
	}, nil
}

func (r *SaleRepository) VoidSale(ctx context.Context, saleID uuid.UUID, reason string) error {
	if r.db == nil {
		return errors.New("database connection pool is not initialized")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// 1. Lock sale transaction FOR UPDATE
	var (
		saleTime time.Time
		isVoid   bool
	)
	query := `
		SELECT sale_time, is_void
		FROM sales_transactions
		WHERE id = $1
		FOR UPDATE
	`
	err = tx.QueryRow(ctx, query, saleID).Scan(&saleTime, &isVoid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSaleNotFound
		}
		return fmt.Errorf("failed to lock sale: %w", err)
	}

	if isVoid {
		return ErrSaleAlreadyVoid
	}

	// Verify same calendar day in local time
	now := time.Now()
	y1, m1, d1 := saleTime.Local().Date()
	y2, m2, d2 := now.Local().Date()
	if y1 != y2 || m1 != m2 || d1 != d2 {
		return fmt.Errorf("%w: sale was on %s, today is %s",
			ErrVoidNotAllowedPastDay, saleTime.Local().Format("2006-01-02"), now.Local().Format("2006-01-02"))
	}

	// 2. Fetch sale items to restore stock
	itemsQuery := `
		SELECT variant_id, quantity
		FROM sales_items
		WHERE sale_id = $1
	`
	rows, err := tx.Query(ctx, itemsQuery, saleID)
	if err != nil {
		return fmt.Errorf("failed to query sale items: %w", err)
	}

	type returnItem struct {
		VariantID uuid.UUID
		Quantity  int
	}
	var returnItems []returnItem
	for rows.Next() {
		var it returnItem
		if err := rows.Scan(&it.VariantID, &it.Quantity); err != nil {
			rows.Close()
			return fmt.Errorf("failed to scan sale item: %w", err)
		}
		returnItems = append(returnItems, it)
	}
	rows.Close()

	// Sort variant IDs ascending before locking for update
	sort.Slice(returnItems, func(i, j int) bool {
		return returnItems[i].VariantID.String() < returnItems[j].VariantID.String()
	})

	// 3. Restore variant stock
	for _, it := range returnItems {
		restoreQuery := `
			UPDATE product_variants
			SET current_stock = current_stock + $1,
			    updated_at = NOW()
			WHERE id = $2
		`
		_, err = tx.Exec(ctx, restoreQuery, it.Quantity, it.VariantID)
		if err != nil {
			return fmt.Errorf("failed to restore stock for variant %s: %w", it.VariantID, err)
		}
	}

	// 4. Update sale as void
	voidQuery := `
		UPDATE sales_transactions
		SET is_void = TRUE,
		    void_reason = $1,
		    voided_at = NOW()
		WHERE id = $2
	`
	_, err = tx.Exec(ctx, voidQuery, reason, saleID)
	if err != nil {
		return fmt.Errorf("failed to void sale: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *SaleRepository) ListSales(ctx context.Context, page, limit int, from, to *time.Time, isVoid *bool) ([]domain.SalesTransaction, int, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection pool is not initialized")
	}

	offset := 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	query := `
		SELECT 
			id, sale_time, total_amount, total_cogs, payment_method, notes,
			is_void, void_reason, voided_at, idempotency_key, created_at,
			COUNT(*) OVER() AS total_count
		FROM sales_transactions
		WHERE ($1::timestamptz IS NULL OR sale_time >= $1)
		  AND ($2::timestamptz IS NULL OR sale_time <= $2)
		  AND ($3::boolean IS NULL OR is_void = $3)
		ORDER BY sale_time DESC, created_at DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.Query(ctx, query, from, to, isVoid, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query sales: %w", err)
	}
	defer rows.Close()

	var sales []domain.SalesTransaction
	totalCount := 0

	for rows.Next() {
		var s domain.SalesTransaction
		if err := rows.Scan(
			&s.ID, &s.SaleTime, &s.TotalAmount, &s.TotalCOGS, &s.PaymentMethod, &s.Notes,
			&s.IsVoid, &s.VoidReason, &s.VoidedAt, &s.IdempotencyKey, &s.CreatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan sale: %w", err)
		}
		sales = append(sales, s)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// Fetch items for each sale
	for i := range sales {
		itemsQuery := `
			SELECT si.id, si.sale_id, si.variant_id, v.label, p.name,
			       si.quantity, si.unit_price, si.unit_cogs, si.subtotal_amount,
			       si.subtotal_cogs, si.created_at
			FROM sales_items si
			JOIN product_variants v ON v.id = si.variant_id
			JOIN products p ON p.id = v.product_id
			WHERE si.sale_id = $1
			ORDER BY si.created_at ASC
		`
		itemRows, err := r.db.Query(ctx, itemsQuery, sales[i].ID)
		if err == nil {
			var items []domain.SalesItem
			for itemRows.Next() {
				var it domain.SalesItem
				if err := itemRows.Scan(
					&it.ID, &it.SaleID, &it.VariantID, &it.VariantLabel, &it.ProductName,
					&it.Quantity, &it.UnitPrice, &it.UnitCOGS, &it.SubtotalAmount,
					&it.SubtotalCOGS, &it.CreatedAt,
				); err == nil {
					items = append(items, it)
				}
			}
			itemRows.Close()
			sales[i].Items = items
		}
	}

	return sales, totalCount, nil
}

func (r *SaleRepository) GetSaleByID(ctx context.Context, id uuid.UUID) (*domain.SalesTransaction, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	query := `
		SELECT id, sale_time, total_amount, total_cogs, payment_method, notes,
		       is_void, void_reason, voided_at, idempotency_key, created_at
		FROM sales_transactions
		WHERE id = $1
	`
	var s domain.SalesTransaction
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.SaleTime, &s.TotalAmount, &s.TotalCOGS, &s.PaymentMethod, &s.Notes,
		&s.IsVoid, &s.VoidReason, &s.VoidedAt, &s.IdempotencyKey, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSaleNotFound
		}
		return nil, fmt.Errorf("failed to get sale: %w", err)
	}

	itemsQuery := `
		SELECT si.id, si.sale_id, si.variant_id, v.label, p.name,
		       si.quantity, si.unit_price, si.unit_cogs, si.subtotal_amount,
		       si.subtotal_cogs, si.created_at
		FROM sales_items si
		JOIN product_variants v ON v.id = si.variant_id
		JOIN products p ON p.id = v.product_id
		WHERE si.sale_id = $1
		ORDER BY si.created_at ASC
	`
	rows, err := r.db.Query(ctx, itemsQuery, id)
	if err == nil {
		var items []domain.SalesItem
		for rows.Next() {
			var it domain.SalesItem
			if err := rows.Scan(
				&it.ID, &it.SaleID, &it.VariantID, &it.VariantLabel, &it.ProductName,
				&it.Quantity, &it.UnitPrice, &it.UnitCOGS, &it.SubtotalAmount,
				&it.SubtotalCOGS, &it.CreatedAt,
			); err == nil {
				items = append(items, it)
			}
		}
		rows.Close()
		s.Items = items
	}

	return &s, nil
}

func (r *SaleRepository) GetSaleByIdempotencyKey(ctx context.Context, key string) (*domain.SalesTransaction, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	var id uuid.UUID
	err := r.db.QueryRow(ctx, `SELECT id FROM sales_transactions WHERE idempotency_key = $1`, key).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetSaleByID(ctx, id)
}
