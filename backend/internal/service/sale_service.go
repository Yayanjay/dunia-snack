package service

import (
	"context"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
)

type SaleService struct {
	repo *repository.SaleRepository
}

func NewSaleService(repo *repository.SaleRepository) *SaleService {
	return &SaleService{repo: repo}
}

func (s *SaleService) Checkout(ctx context.Context, req *domain.CreateSaleRequest) (*domain.SalesTransaction, error) {
	return s.repo.CreateSale(ctx, req)
}

func (s *SaleService) Void(ctx context.Context, saleID uuid.UUID, reason string) error {
	return s.repo.VoidSale(ctx, saleID, reason)
}

func (s *SaleService) List(ctx context.Context, page, limit int, from, to *time.Time, isVoid *bool) ([]domain.SalesTransaction, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.ListSales(ctx, page, limit, from, to, isVoid)
}

func (s *SaleService) GetByID(ctx context.Context, id uuid.UUID) (*domain.SalesTransaction, error) {
	return s.repo.GetSaleByID(ctx, id)
}
