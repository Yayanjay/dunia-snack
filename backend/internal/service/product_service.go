package service

import (
	"context"
	"errors"
	"fmt"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrNotFound       = errors.New("resource not found")
	ErrInvalidPayload = errors.New("invalid request payload")
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// --- Products ---

func (s *ProductService) ListProducts(ctx context.Context, activeOnly bool) ([]domain.Product, error) {
	return s.repo.ListProducts(ctx, activeOnly)
}

func (s *ProductService) GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *ProductService) CreateProduct(ctx context.Context, req domain.CreateProductRequest) (*domain.Product, error) {
	if req.Name == "" || req.Category == "" {
		return nil, fmt.Errorf("%w: name and category are required", ErrInvalidPayload)
	}

	product := &domain.Product{
		Name:     req.Name,
		Category: req.Category,
		Notes:    req.Notes,
		IsActive: true,
	}

	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, id uuid.UUID, req domain.UpdateProductRequest) (*domain.Product, error) {
	p, err := s.GetProduct(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Category != nil {
		p.Category = *req.Category
	}
	if req.Notes != nil {
		p.Notes = req.Notes
	}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateProduct(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// --- Product Variants ---

func (s *ProductService) ListVariants(ctx context.Context, productID *uuid.UUID, activeOnly bool) ([]domain.ProductVariant, error) {
	return s.repo.ListVariants(ctx, productID, activeOnly)
}

func (s *ProductService) GetVariant(ctx context.Context, id uuid.UUID) (*domain.ProductVariant, error) {
	v, err := s.repo.GetVariantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	return v, nil
}

func (s *ProductService) CreateVariant(ctx context.Context, req domain.CreateVariantRequest) (*domain.ProductVariant, error) {
	if req.Label == "" {
		return nil, fmt.Errorf("%w: label is required", ErrInvalidPayload)
	}
	if req.TargetWeightGrams.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: target weight must be greater than zero", ErrInvalidPayload)
	}
	if req.SellingPrice.IsNegative() {
		return nil, fmt.Errorf("%w: selling price cannot be negative", ErrInvalidPayload)
	}

	// Verify product exists
	_, err := s.GetProduct(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}

	minStock := 5
	if req.MinStockAlert != nil {
		minStock = *req.MinStockAlert
	}

	v := &domain.ProductVariant{
		ProductID:         req.ProductID,
		Label:             req.Label,
		TargetWeightGrams: req.TargetWeightGrams,
		SellingPrice:      req.SellingPrice,
		MinStockAlert:     minStock,
		IsActive:          true,
	}

	if err := s.repo.CreateVariant(ctx, v); err != nil {
		return nil, err
	}

	if len(req.Recipe) > 0 {
		if err := s.repo.SetRecipe(ctx, v.ID, req.Recipe); err != nil {
			return nil, fmt.Errorf("failed to save recipe for variant: %w", err)
		}
		recipe, _ := s.repo.GetRecipeByVariantID(ctx, v.ID)
		v.Recipe = recipe
	}

	return v, nil
}

func (s *ProductService) UpdateVariant(ctx context.Context, id uuid.UUID, req domain.UpdateVariantRequest) (*domain.ProductVariant, error) {
	v, err := s.GetVariant(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Label != nil {
		v.Label = *req.Label
	}
	if req.TargetWeightGrams != nil {
		if req.TargetWeightGrams.LessThanOrEqual(decimal.Zero) {
			return nil, fmt.Errorf("%w: target weight must be > 0", ErrInvalidPayload)
		}
		v.TargetWeightGrams = *req.TargetWeightGrams
	}
	if req.SellingPrice != nil {
		if req.SellingPrice.IsNegative() {
			return nil, fmt.Errorf("%w: selling price cannot be negative", ErrInvalidPayload)
		}
		v.SellingPrice = *req.SellingPrice
	}
	if req.MinStockAlert != nil {
		v.MinStockAlert = *req.MinStockAlert
	}
	if req.IsActive != nil {
		v.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateVariant(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

// --- Packaging Materials ---

func (s *ProductService) ListPackagingMaterials(ctx context.Context, activeOnly bool) ([]domain.PackagingMaterial, error) {
	return s.repo.ListPackagingMaterials(ctx, activeOnly)
}

func (s *ProductService) GetPackagingMaterial(ctx context.Context, id uuid.UUID) (*domain.PackagingMaterial, error) {
	m, err := s.repo.GetPackagingMaterialByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrNotFound
	}
	return m, nil
}

func (s *ProductService) CreatePackagingMaterial(ctx context.Context, req domain.CreatePackagingRequest) (*domain.PackagingMaterial, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("%w: material name is required", ErrInvalidPayload)
	}
	if req.UnitCost.IsNegative() {
		return nil, fmt.Errorf("%w: unit cost cannot be negative", ErrInvalidPayload)
	}
	if req.StockQuantity < 0 {
		return nil, fmt.Errorf("%w: stock quantity cannot be negative", ErrInvalidPayload)
	}

	unit := "pcs"
	if req.Unit != "" {
		unit = req.Unit
	}

	m := &domain.PackagingMaterial{
		Name:          req.Name,
		Unit:          unit,
		UnitCost:      req.UnitCost,
		StockQuantity: req.StockQuantity,
		IsActive:      true,
	}

	if err := s.repo.CreatePackagingMaterial(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *ProductService) UpdatePackagingMaterial(ctx context.Context, id uuid.UUID, req domain.UpdatePackagingRequest) (*domain.PackagingMaterial, error) {
	m, err := s.GetPackagingMaterial(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Unit != nil {
		m.Unit = *req.Unit
	}
	if req.UnitCost != nil {
		if req.UnitCost.IsNegative() {
			return nil, fmt.Errorf("%w: unit cost cannot be negative", ErrInvalidPayload)
		}
		m.UnitCost = *req.UnitCost
	}
	if req.StockQuantity != nil {
		if *req.StockQuantity < 0 {
			return nil, fmt.Errorf("%w: stock cannot be negative", ErrInvalidPayload)
		}
		m.StockQuantity = *req.StockQuantity
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}

	if err := s.repo.UpdatePackagingMaterial(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// --- Recipe ---

func (s *ProductService) SetVariantRecipe(ctx context.Context, variantID uuid.UUID, recipe []domain.RecipeInput) ([]domain.RecipeItem, error) {
	_, err := s.GetVariant(ctx, variantID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.SetRecipe(ctx, variantID, recipe); err != nil {
		return nil, err
	}

	return s.repo.GetRecipeByVariantID(ctx, variantID)
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	_, err := s.GetProduct(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.DeleteProduct(ctx, id)
}

func (s *ProductService) DeleteVariant(ctx context.Context, id uuid.UUID) error {
	_, err := s.GetVariant(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.DeleteVariant(ctx, id)
}

func (s *ProductService) DeletePackagingMaterial(ctx context.Context, id uuid.UUID) error {
	_, err := s.GetPackagingMaterial(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.DeletePackagingMaterial(ctx, id)
}

