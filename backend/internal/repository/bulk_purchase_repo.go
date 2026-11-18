package repository

import (
	"context"
	"errors"
	"fmt"

	"dunia-snack-erp/backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BulkPurchaseRepository struct {
	db *pgxpool.Pool
}

func NewBulkPurchaseRepository(db *pgxpool.Pool) *BulkPurchaseRepository {
	return &BulkPurchaseRepository{db: db}
}

func (r *BulkPurchaseRepository) Create(ctx context.Context, lot *domain.RawBulkLot) (*domain.RawBulkLot, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	query := `
		INSERT INTO raw_bulk_lots (
			product_id, purchase_date, gross_weight_grams, remaining_weight_grams,
			total_cost, cost_per_gram, vendor_note
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, product_id, purchase_date::text, gross_weight_grams, remaining_weight_grams,
		          total_cost, cost_per_gram, vendor_note, created_at
	`

	var created domain.RawBulkLot
	err := r.db.QueryRow(
		ctx, query,
		lot.ProductID, lot.PurchaseDate, lot.GrossWeightGrams, lot.RemainingWeightGrams,
		lot.TotalCost, lot.CostPerGram, lot.VendorNote,
	).Scan(
		&created.ID, &created.ProductID, &created.PurchaseDate, &created.GrossWeightGrams,
		&created.RemainingWeightGrams, &created.TotalCost, &created.CostPerGram,
		&created.VendorNote, &created.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert raw bulk lot: %w", err)
	}

	// Fetch product name
	_ = r.db.QueryRow(ctx, `SELECT name FROM products WHERE id = $1`, created.ProductID).Scan(&created.ProductName)

	return &created, nil
}

func (r *BulkPurchaseRepository) List(ctx context.Context, availableOnly bool, productID *uuid.UUID, page, limit int) ([]domain.RawBulkLot, int, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection pool is not initialized")
	}

	offset := 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	query := `
		SELECT 
			l.id, l.product_id, p.name AS product_name, l.purchase_date::text,
			l.gross_weight_grams, l.remaining_weight_grams, l.total_cost,
			l.cost_per_gram, l.vendor_note, l.created_at,
			COUNT(*) OVER() AS total_count
		FROM raw_bulk_lots l
		JOIN products p ON p.id = l.product_id
		WHERE ($1 = false OR l.remaining_weight_grams > 0)
		  AND ($2::uuid IS NULL OR l.product_id = $2)
		ORDER BY l.purchase_date DESC, l.created_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, availableOnly, productID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query bulk purchase lots: %w", err)
	}
	defer rows.Close()

	var lots []domain.RawBulkLot
	totalCount := 0

	for rows.Next() {
		var lot domain.RawBulkLot
		if err := rows.Scan(
			&lot.ID, &lot.ProductID, &lot.ProductName, &lot.PurchaseDate,
			&lot.GrossWeightGrams, &lot.RemainingWeightGrams, &lot.TotalCost,
			&lot.CostPerGram, &lot.VendorNote, &lot.CreatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan bulk purchase lot: %w", err)
		}
		lots = append(lots, lot)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return lots, totalCount, nil
}

func (r *BulkPurchaseRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.RawBulkLot, error) {
	if r.db == nil {
		return nil, errors.New("database connection pool is not initialized")
	}

	query := `
		SELECT 
			l.id, l.product_id, p.name AS product_name, l.purchase_date::text,
			l.gross_weight_grams, l.remaining_weight_grams, l.total_cost,
			l.cost_per_gram, l.vendor_note, l.created_at
		FROM raw_bulk_lots l
		JOIN products p ON p.id = l.product_id
		WHERE l.id = $1
	`

	var lot domain.RawBulkLot
	err := r.db.QueryRow(ctx, query, id).Scan(
		&lot.ID, &lot.ProductID, &lot.ProductName, &lot.PurchaseDate,
		&lot.GrossWeightGrams, &lot.RemainingWeightGrams, &lot.TotalCost,
		&lot.CostPerGram, &lot.VendorNote, &lot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get bulk purchase lot: %w", err)
	}

	return &lot, nil
}
