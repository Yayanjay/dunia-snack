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

var ErrNotFound = errors.New("resource not found")

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

// --- Products ---

func (r *ProductRepository) ListProducts(ctx context.Context, activeOnly bool) ([]domain.Product, error) {
	query := `
		SELECT 
			p.id, p.name, p.category, p.notes, p.is_active, p.created_at, p.updated_at,
			COUNT(v.id) AS variants_count
		FROM products p
		LEFT JOIN product_variants v ON v.product_id = p.id
		WHERE ($1 = false OR p.is_active = true)
		GROUP BY p.id
		ORDER BY p.name ASC
	`
	rows, err := r.db.Query(ctx, query, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Category, &p.Notes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
			&p.VariantsCount,
		); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *ProductRepository) GetProductByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	query := `
		SELECT id, name, category, notes, is_active, created_at, updated_at
		FROM products
		WHERE id = $1
	`
	var p domain.Product
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.Category, &p.Notes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get product by id: %w", err)
	}
	return &p, nil
}

func (r *ProductRepository) CreateProduct(ctx context.Context, p *domain.Product) error {
	query := `
		INSERT INTO products (name, category, notes, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query, p.Name, p.Category, p.Notes, p.IsActive).
		Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, p *domain.Product) error {
	query := `
		UPDATE products
		SET name = $1, category = $2, notes = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query, p.Name, p.Category, p.Notes, p.IsActive, p.ID).
		Scan(&p.UpdatedAt)
}

// --- Product Variants ---

func (r *ProductRepository) ListVariants(ctx context.Context, productID *uuid.UUID, activeOnly bool) ([]domain.ProductVariant, error) {
	query := `
		SELECT 
			v.id, v.product_id, p.name AS product_name, v.label, v.target_weight_grams,
			v.selling_price, v.current_stock, v.hpp_last, v.min_stock_alert, v.is_active,
			v.created_at, v.updated_at
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE ($1::uuid IS NULL OR v.product_id = $1)
		  AND ($2 = false OR v.is_active = true)
		ORDER BY p.name ASC, v.target_weight_grams ASC
	`
	rows, err := r.db.Query(ctx, query, productID, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list variants: %w", err)
	}
	defer rows.Close()

	var variants []domain.ProductVariant
	for rows.Next() {
		var v domain.ProductVariant
		if err := rows.Scan(
			&v.ID, &v.ProductID, &v.ProductName, &v.Label, &v.TargetWeightGrams,
			&v.SellingPrice, &v.CurrentStock, &v.HPPLast, &v.MinStockAlert, &v.IsActive,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan variant: %w", err)
		}
		variants = append(variants, v)
	}

	// Fetch recipes for all variants
	for i := range variants {
		recipe, err := r.GetRecipeByVariantID(ctx, variants[i].ID)
		if err == nil {
			variants[i].Recipe = recipe
		}
	}

	return variants, rows.Err()
}

func (r *ProductRepository) GetVariantByID(ctx context.Context, id uuid.UUID) (*domain.ProductVariant, error) {
	query := `
		SELECT 
			v.id, v.product_id, p.name AS product_name, v.label, v.target_weight_grams,
			v.selling_price, v.current_stock, v.hpp_last, v.min_stock_alert, v.is_active,
			v.created_at, v.updated_at
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.id = $1
	`
	var v domain.ProductVariant
	err := r.db.QueryRow(ctx, query, id).Scan(
		&v.ID, &v.ProductID, &v.ProductName, &v.Label, &v.TargetWeightGrams,
		&v.SellingPrice, &v.CurrentStock, &v.HPPLast, &v.MinStockAlert, &v.IsActive,
		&v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get variant by id: %w", err)
	}

	recipe, err := r.GetRecipeByVariantID(ctx, v.ID)
	if err == nil {
		v.Recipe = recipe
	}

	return &v, nil
}

func (r *ProductRepository) CreateVariant(ctx context.Context, v *domain.ProductVariant) error {
	query := `
		INSERT INTO product_variants (
			product_id, label, target_weight_grams, selling_price, min_stock_alert, is_active
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, current_stock, hpp_last, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		v.ProductID, v.Label, v.TargetWeightGrams, v.SellingPrice, v.MinStockAlert, v.IsActive,
	).Scan(&v.ID, &v.CurrentStock, &v.HPPLast, &v.CreatedAt, &v.UpdatedAt)
}

func (r *ProductRepository) UpdateVariant(ctx context.Context, v *domain.ProductVariant) error {
	query := `
		UPDATE product_variants
		SET label = $1, target_weight_grams = $2, selling_price = $3, min_stock_alert = $4, is_active = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		v.Label, v.TargetWeightGrams, v.SellingPrice, v.MinStockAlert, v.IsActive, v.ID,
	).Scan(&v.UpdatedAt)
}

// --- Packaging Materials ---

func (r *ProductRepository) ListPackagingMaterials(ctx context.Context, activeOnly bool) ([]domain.PackagingMaterial, error) {
	query := `
		SELECT id, name, unit, unit_cost, stock_quantity, is_active, created_at, updated_at
		FROM packaging_materials
		WHERE ($1 = false OR is_active = true)
		ORDER BY name ASC
	`
	rows, err := r.db.Query(ctx, query, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list packaging materials: %w", err)
	}
	defer rows.Close()

	var materials []domain.PackagingMaterial
	for rows.Next() {
		var m domain.PackagingMaterial
		if err := rows.Scan(
			&m.ID, &m.Name, &m.Unit, &m.UnitCost, &m.StockQuantity, &m.IsActive,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan packaging material: %w", err)
		}
		materials = append(materials, m)
	}
	return materials, rows.Err()
}

func (r *ProductRepository) GetPackagingMaterialByID(ctx context.Context, id uuid.UUID) (*domain.PackagingMaterial, error) {
	query := `
		SELECT id, name, unit, unit_cost, stock_quantity, is_active, created_at, updated_at
		FROM packaging_materials
		WHERE id = $1
	`
	var m domain.PackagingMaterial
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.Name, &m.Unit, &m.UnitCost, &m.StockQuantity, &m.IsActive,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get packaging material by id: %w", err)
	}
	return &m, nil
}

func (r *ProductRepository) CreatePackagingMaterial(ctx context.Context, m *domain.PackagingMaterial) error {
	query := `
		INSERT INTO packaging_materials (name, unit, unit_cost, stock_quantity, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query, m.Name, m.Unit, m.UnitCost, m.StockQuantity, m.IsActive).
		Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

func (r *ProductRepository) UpdatePackagingMaterial(ctx context.Context, m *domain.PackagingMaterial) error {
	query := `
		UPDATE packaging_materials
		SET name = $1, unit = $2, unit_cost = $3, stock_quantity = $4, is_active = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query, m.Name, m.Unit, m.UnitCost, m.StockQuantity, m.IsActive, m.ID).
		Scan(&m.UpdatedAt)
}

// --- Product Recipes (BOM) ---

func (r *ProductRepository) GetRecipeByVariantID(ctx context.Context, variantID uuid.UUID) ([]domain.RecipeItem, error) {
	query := `
		SELECT r.material_id, m.name AS material_name, r.quantity, m.unit_cost
		FROM product_recipes r
		JOIN packaging_materials m ON m.id = r.material_id
		WHERE r.variant_id = $1
		ORDER BY m.name ASC
	`
	rows, err := r.db.Query(ctx, query, variantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get recipe: %w", err)
	}
	defer rows.Close()

	var items []domain.RecipeItem
	for rows.Next() {
		var item domain.RecipeItem
		if err := rows.Scan(&item.MaterialID, &item.MaterialName, &item.Quantity, &item.UnitCost); err != nil {
			return nil, fmt.Errorf("failed to scan recipe item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ProductRepository) SetRecipe(ctx context.Context, variantID uuid.UUID, items []domain.RecipeInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Clear old recipe items
	_, err = tx.Exec(ctx, "DELETE FROM product_recipes WHERE variant_id = $1", variantID)
	if err != nil {
		return fmt.Errorf("failed to clear existing recipe: %w", err)
	}

	// Insert new recipe items
	for _, item := range items {
		if item.Quantity <= 0 {
			continue
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO product_recipes (variant_id, material_id, quantity)
			VALUES ($1, $2, $3)
		`, variantID, item.MaterialID, item.Quantity)
		if err != nil {
			return fmt.Errorf("failed to insert recipe item: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// DeleteProduct deletes or deactivates a master product
func (r *ProductRepository) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var count int
	_ = tx.QueryRow(ctx, "SELECT COUNT(*) FROM raw_bulk_lots WHERE product_id = $1", id).Scan(&count)
	if count > 0 {
		_, err = tx.Exec(ctx, "UPDATE products SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE product_variants SET is_active = false, updated_at = NOW() WHERE product_id = $1", id)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	_, _ = tx.Exec(ctx, "DELETE FROM product_recipes WHERE variant_id IN (SELECT id FROM product_variants WHERE product_id = $1)", id)
	_, _ = tx.Exec(ctx, "DELETE FROM product_variants WHERE product_id = $1", id)
	res, err := tx.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		_, _ = tx.Exec(ctx, "UPDATE products SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		return tx.Commit(ctx)
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

// DeleteVariant deletes or deactivates a product variant
func (r *ProductRepository) DeleteVariant(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var saleCount, repackCount int
	_ = tx.QueryRow(ctx, "SELECT COUNT(*) FROM sales_items WHERE variant_id = $1", id).Scan(&saleCount)
	_ = tx.QueryRow(ctx, "SELECT COUNT(*) FROM repacking_outputs WHERE variant_id = $1", id).Scan(&repackCount)

	if saleCount > 0 || repackCount > 0 {
		_, err = tx.Exec(ctx, "UPDATE product_variants SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	_, _ = tx.Exec(ctx, "DELETE FROM product_recipes WHERE variant_id = $1", id)
	res, err := tx.Exec(ctx, "DELETE FROM product_variants WHERE id = $1", id)
	if err != nil {
		_, _ = tx.Exec(ctx, "UPDATE product_variants SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		return tx.Commit(ctx)
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

// DeletePackagingMaterial deletes or deactivates a packaging material
func (r *ProductRepository) DeletePackagingMaterial(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var recipeCount int
	_ = tx.QueryRow(ctx, "SELECT COUNT(*) FROM product_recipes WHERE material_id = $1", id).Scan(&recipeCount)
	if recipeCount > 0 {
		_, err = tx.Exec(ctx, "UPDATE packaging_materials SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	res, err := tx.Exec(ctx, "DELETE FROM packaging_materials WHERE id = $1", id)
	if err != nil {
		_, _ = tx.Exec(ctx, "UPDATE packaging_materials SET is_active = false, updated_at = NOW() WHERE id = $1", id)
		return tx.Commit(ctx)
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}
