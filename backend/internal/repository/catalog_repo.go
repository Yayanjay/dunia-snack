package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CatalogRepository struct {
	db *sql.DB
}

func NewCatalogRepository(db *sql.DB) *CatalogRepository {
	return &CatalogRepository{db: db}
}

func (r *CatalogRepository) ListProducts(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, category, notes, is_active, created_at, updated_at
		FROM products
		WHERE is_active = 1
		ORDER BY category ASC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Product, 0)
	for rows.Next() {
		var p domain.Product
		var active int
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Notes, &active, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.IsActive = active == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *CatalogRepository) CreateProduct(ctx context.Context, req domain.CreateProductRequest) (*domain.Product, error) {
	id := uuid.NewString()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO products (id, name, category, notes, is_active)
		VALUES (?, ?, ?, ?, 1)
	`, id, req.Name, req.Category, req.Notes)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("PRODUCT_EXISTS", "Nama produk snack sudah terdaftar")
		}
		return nil, err
	}
	return r.GetProductByID(ctx, id)
}

func (r *CatalogRepository) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	var p domain.Product
	var active int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, category, notes, is_active, created_at, updated_at
		FROM products
		WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.Category, &p.Notes, &active, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("PRODUCT_NOT_FOUND", "Produk tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	p.IsActive = active == 1
	return &p, nil
}

func (r *CatalogRepository) UpdateProduct(ctx context.Context, id string, req domain.UpdateProductRequest) (*domain.Product, error) {
	cur, err := r.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name := cur.Name
	category := cur.Category
	notes := cur.Notes
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	if req.Notes != nil {
		notes = strings.TrimSpace(*req.Notes)
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE products
		SET name = ?, category = ?, notes = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND is_active = 1
	`, name, category, notes, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("PRODUCT_EXISTS", "Nama produk sudah digunakan")
		}
		return nil, err
	}
	return r.GetProductByID(ctx, id)
}

func (r *CatalogRepository) DeleteProduct(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE products
		SET is_active = 0, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND is_active = 1
	`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound("PRODUCT_NOT_FOUND", "Produk tidak ditemukan")
	}
	return nil
}

func (r *CatalogRepository) ListVariants(ctx context.Context) ([]domain.ProductVariant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			v.id, v.product_id, p.name, p.category, v.label,
			v.target_weight_grams, v.selling_price, v.hpp_avg, v.hpp_last,
			v.current_stock, v.min_stock_alert, v.is_active, v.created_at, v.updated_at
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.is_active = 1 AND p.is_active = 1
		ORDER BY p.category ASC, p.name ASC, v.target_weight_grams ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	variants := make([]domain.ProductVariant, 0)
	byID := make(map[string]int)
	for rows.Next() {
		var v domain.ProductVariant
		var active int
		if err := rows.Scan(
			&v.ID, &v.ProductID, &v.ProductName, &v.Category, &v.Label,
			&v.TargetWeightGrams, &v.SellingPrice, &v.HPPAvg, &v.HPPLast,
			&v.CurrentStock, &v.MinStockAlert, &active, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		v.IsActive = active == 1
		v.BOM = make([]domain.BOMItem, 0)
		byID[v.ID] = len(variants)
		variants = append(variants, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	bomRows, err := r.db.QueryContext(ctx, `
		SELECT b.variant_id, b.material_id, m.name, m.unit, m.avg_unit_cost, b.quantity
		FROM variant_packaging_bom b
		JOIN packaging_materials m ON m.id = b.material_id
		ORDER BY m.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer bomRows.Close()

	for bomRows.Next() {
		var variantID string
		var item domain.BOMItem
		var avgStr string
		if err := bomRows.Scan(&variantID, &item.MaterialID, &item.MaterialName, &item.Unit, &avgStr, &item.Quantity); err != nil {
			return nil, err
		}
		dec, err := decimal.NewFromString(avgStr)
		if err != nil {
			return nil, err
		}
		item.AvgUnitCost = dec
		if idx, ok := byID[variantID]; ok {
			variants[idx].BOM = append(variants[idx].BOM, item)
		}
	}

	return variants, bomRows.Err()
}

func (r *CatalogRepository) GetVariantByID(ctx context.Context, id string) (*domain.ProductVariant, error) {
	variants, err := r.ListVariants(ctx)
	if err != nil {
		return nil, err
	}
	for i := range variants {
		if variants[i].ID == id {
			return &variants[i], nil
		}
	}
	return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian produk tidak ditemukan")
}

func (r *CatalogRepository) CreateVariant(ctx context.Context, req domain.CreateVariantRequest) (*domain.ProductVariant, error) {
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
		return nil, domain.ErrNotFound("PRODUCT_NOT_FOUND", "Produk induk tidak ditemukan")
	}

	id := uuid.NewString()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO product_variants (id, product_id, label, target_weight_grams, selling_price, min_stock_alert, is_active)
		VALUES (?, ?, ?, ?, ?, ?, 1)
	`, id, req.ProductID, req.Label, req.TargetWeightGrams, req.SellingPrice, req.MinStockAlert)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("VARIANT_EXISTS", "Label varian sudah ada pada produk ini")
		}
		return nil, err
	}

	for _, b := range req.BOM {
		var mExists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM packaging_materials WHERE id = ? AND is_active = 1`, b.MaterialID).Scan(&mExists); err != nil {
			return nil, err
		}
		if mExists == 0 {
			return nil, domain.ErrBadRequest("MATERIAL_NOT_FOUND", "Bahan kemasan tidak ditemukan")
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO variant_packaging_bom (variant_id, material_id, quantity)
			VALUES (?, ?, ?)
		`, id, b.MaterialID, b.Quantity); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetVariantByID(ctx, id)
}

func (r *CatalogRepository) UpdateVariant(ctx context.Context, id string, req domain.UpdateVariantRequest) (*domain.ProductVariant, error) {
	tx, err := BeginImmediate(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var curLabel string
	var curWeight, curPrice, curMinAlert int64
	err = tx.QueryRowContext(ctx, `
		SELECT label, target_weight_grams, selling_price, min_stock_alert
		FROM product_variants
		WHERE id = ? AND is_active = 1
	`, id).Scan(&curLabel, &curWeight, &curPrice, &curMinAlert)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Label != nil {
		curLabel = strings.TrimSpace(*req.Label)
	}
	if req.TargetWeightGrams != nil {
		curWeight = *req.TargetWeightGrams
	}
	if req.SellingPrice != nil {
		curPrice = *req.SellingPrice
	}
	if req.MinStockAlert != nil {
		curMinAlert = *req.MinStockAlert
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE product_variants
		SET label = ?, target_weight_grams = ?, selling_price = ?, min_stock_alert = ?,
		    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, curLabel, curWeight, curPrice, curMinAlert, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("VARIANT_EXISTS", "Label varian sudah digunakan pada produk ini")
		}
		return nil, err
	}

	if req.BOM != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM variant_packaging_bom WHERE variant_id = ?`, id); err != nil {
			return nil, err
		}
		for _, b := range *req.BOM {
			var mExists int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM packaging_materials WHERE id = ? AND is_active = 1`, b.MaterialID).Scan(&mExists); err != nil {
				return nil, err
			}
			if mExists == 0 {
				return nil, domain.ErrBadRequest("MATERIAL_NOT_FOUND", "Bahan kemasan di BOM tidak ditemukan")
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO variant_packaging_bom (variant_id, material_id, quantity)
				VALUES (?, ?, ?)
			`, id, b.MaterialID, b.Quantity); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetVariantByID(ctx, id)
}

func (r *CatalogRepository) DeleteVariant(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE product_variants
		SET is_active = 0, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND is_active = 1
	`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound("VARIANT_NOT_FOUND", "Varian tidak ditemukan")
	}
	return nil
}

func (r *CatalogRepository) ListMaterials(ctx context.Context) ([]domain.PackagingMaterial, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, unit, avg_unit_cost, current_stock, min_stock_alert, is_active, created_at, updated_at
		FROM packaging_materials
		WHERE is_active = 1
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.PackagingMaterial, 0)
	for rows.Next() {
		var m domain.PackagingMaterial
		var avgStr string
		var active int
		if err := rows.Scan(&m.ID, &m.Name, &m.Unit, &avgStr, &m.CurrentStock, &m.MinStockAlert, &active, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		dec, err := decimal.NewFromString(avgStr)
		if err != nil {
			return nil, err
		}
		m.AvgUnitCost = dec
		m.IsActive = active == 1
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *CatalogRepository) GetMaterialByID(ctx context.Context, id string) (*domain.PackagingMaterial, error) {
	var m domain.PackagingMaterial
	var avgStr string
	var active int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, unit, avg_unit_cost, current_stock, min_stock_alert, is_active, created_at, updated_at
		FROM packaging_materials
		WHERE id = ?
	`, id).Scan(&m.ID, &m.Name, &m.Unit, &avgStr, &m.CurrentStock, &m.MinStockAlert, &active, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("MATERIAL_NOT_FOUND", "Bahan kemasan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	dec, err := decimal.NewFromString(avgStr)
	if err != nil {
		return nil, err
	}
	m.AvgUnitCost = dec
	m.IsActive = active == 1
	return &m, nil
}

func (r *CatalogRepository) CreateMaterial(ctx context.Context, req domain.CreatePackagingMaterialRequest) (*domain.PackagingMaterial, error) {
	id := uuid.NewString()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO packaging_materials (id, name, unit, avg_unit_cost, current_stock, min_stock_alert, is_active)
		VALUES (?, ?, ?, '0.00', 0, ?, 1)
	`, id, req.Name, req.Unit, req.MinStockAlert)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("MATERIAL_EXISTS", "Nama bahan kemasan sudah terdaftar")
		}
		return nil, err
	}
	return r.GetMaterialByID(ctx, id)
}

func (r *CatalogRepository) UpdateMaterial(ctx context.Context, id string, req domain.UpdatePackagingMaterialRequest) (*domain.PackagingMaterial, error) {
	cur, err := r.GetMaterialByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name := cur.Name
	unit := cur.Unit
	minAlert := cur.MinStockAlert
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Unit != nil {
		unit = strings.TrimSpace(*req.Unit)
	}
	if req.MinStockAlert != nil {
		minAlert = *req.MinStockAlert
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE packaging_materials
		SET name = ?, unit = ?, min_stock_alert = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND is_active = 1
	`, name, unit, minAlert, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, domain.ErrConflict("MATERIAL_EXISTS", "Nama bahan kemasan sudah digunakan")
		}
		return nil, err
	}
	return r.GetMaterialByID(ctx, id)
}

func (r *CatalogRepository) DeleteMaterial(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE packaging_materials
		SET is_active = 0, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ? AND is_active = 1
	`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound("MATERIAL_NOT_FOUND", "Bahan kemasan tidak ditemukan")
	}
	return nil
}
