package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BulkPurchaseService struct {
	repo        *repository.BulkPurchaseRepository
	productRepo *repository.ProductRepository
}

func NewBulkPurchaseService(repo *repository.BulkPurchaseRepository, productRepo *repository.ProductRepository) *BulkPurchaseService {
	return &BulkPurchaseService{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *BulkPurchaseService) CreateBulkPurchase(ctx context.Context, req *domain.CreateBulkPurchaseRequest) (*domain.RawBulkLot, error) {
	productID := req.GetProductID()
	if productID == uuid.Nil {
		return nil, errors.New("product_id or snack_id is required")
	}

	if req.GrossWeightGrams.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("gross_weight_grams must be greater than zero")
	}

	if req.TotalCost.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("total_cost must be greater than zero")
	}

	// Verify product exists and is active
	product, err := s.productRepo.GetProductByID(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify product: %w", err)
	}
	if product == nil {
		return nil, errors.New("product not found")
	}
	if !product.IsActive {
		return nil, errors.New("cannot create bulk purchase for inactive product")
	}

	purchaseDate := req.PurchaseDate
	if purchaseDate == "" {
		purchaseDate = time.Now().Format("2006-01-02")
	} else {
		// Validate date format YYYY-MM-DD
		if _, err := time.Parse("2006-01-02", purchaseDate); err != nil {
			return nil, fmt.Errorf("invalid purchase_date format, expected YYYY-MM-DD: %w", err)
		}
	}

	// Calculate cost_per_gram with high precision (6 decimal places)
	costPerGram := req.TotalCost.Div(req.GrossWeightGrams).Round(6)

	lot := &domain.RawBulkLot{
		ProductID:            productID,
		PurchaseDate:         purchaseDate,
		GrossWeightGrams:     req.GrossWeightGrams,
		RemainingWeightGrams: req.GrossWeightGrams,
		TotalCost:            req.TotalCost,
		CostPerGram:          costPerGram,
		VendorNote:           req.VendorNote,
	}

	return s.repo.Create(ctx, lot)
}

func (s *BulkPurchaseService) ListBulkPurchases(ctx context.Context, availableOnly bool, productID *uuid.UUID, page, limit int) ([]domain.RawBulkLot, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.List(ctx, availableOnly, productID, page, limit)
}

func (s *BulkPurchaseService) GetBulkPurchaseByID(ctx context.Context, id uuid.UUID) (*domain.RawBulkLot, error) {
	return s.repo.GetByID(ctx, id)
}
