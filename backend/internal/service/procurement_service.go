package service

import (
	"context"
	"strings"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type ProcurementService struct {
	repo *repository.ProcurementRepository
}

func NewProcurementService(repo *repository.ProcurementRepository) *ProcurementService {
	return &ProcurementService{repo: repo}
}

func (s *ProcurementService) CreateBulkPurchase(ctx context.Context, req domain.CreateBulkPurchaseRequest) (*domain.BulkPurchase, error) {
	req.ProductID = strings.TrimSpace(req.ProductID)
	req.PurchaseDate = strings.TrimSpace(req.PurchaseDate)
	req.VendorNotes = strings.TrimSpace(req.VendorNotes)

	if req.ProductID == "" {
		return nil, domain.ErrBadRequest("INVALID_PRODUCT", "Produk snack wajib dipilih")
	}
	if req.PurchaseDate == "" {
		req.PurchaseDate = time.Now().UTC().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", req.PurchaseDate); err != nil {
		return nil, domain.ErrBadRequest("INVALID_DATE", "Format tanggal beli harus YYYY-MM-DD")
	}

	grossWeight, totalCost, costPerGram, err := CalcBulkPurchase(req.PackWeightGrams, req.PackQty, req.UnitPackPrice, req.ShippingCost)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateBulkPurchase(ctx, req, grossWeight, totalCost, costPerGram)
}

func (s *ProcurementService) ListBulkPurchases(ctx context.Context, onlyActive bool) ([]domain.BulkPurchase, error) {
	return s.repo.ListBulkPurchases(ctx, onlyActive)
}

func (s *ProcurementService) CreatePackagingPurchase(ctx context.Context, req domain.CreatePackagingPurchaseRequest) (*domain.PackagingPurchase, error) {
	req.MaterialID = strings.TrimSpace(req.MaterialID)
	req.PurchaseDate = strings.TrimSpace(req.PurchaseDate)
	req.VendorNotes = strings.TrimSpace(req.VendorNotes)

	if req.MaterialID == "" {
		return nil, domain.ErrBadRequest("INVALID_MATERIAL", "Bahan kemasan wajib dipilih")
	}
	if req.PurchaseDate == "" {
		req.PurchaseDate = time.Now().UTC().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", req.PurchaseDate); err != nil {
		return nil, domain.ErrBadRequest("INVALID_DATE", "Format tanggal beli harus YYYY-MM-DD")
	}
	if req.QuantityAdded <= 0 {
		return nil, domain.ErrBadRequest("INVALID_QTY", "Jumlah bahan yang dibeli harus > 0")
	}
	if req.TotalCost < 0 {
		return nil, domain.ErrBadRequest("INVALID_COST", "Total harga tidak boleh negatif")
	}

	return s.repo.CreatePackagingPurchase(ctx, req, CalcPackagingWeightedAvg)
}

func (s *ProcurementService) ListPackagingPurchases(ctx context.Context) ([]domain.PackagingPurchase, error) {
	return s.repo.ListPackagingPurchases(ctx)
}
