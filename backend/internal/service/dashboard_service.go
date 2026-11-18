package service

import (
	"context"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type DashboardService struct {
	repo *repository.DashboardRepository
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetSummary(ctx context.Context, from, to *time.Time) (*domain.DashboardSummary, error) {
	return s.repo.GetSummary(ctx, from, to)
}

func (s *DashboardService) GetBestSellers(ctx context.Context, from, to *time.Time, limit int) ([]domain.BestSellerSKU, error) {
	return s.repo.GetBestSellers(ctx, from, to, limit)
}

func (s *DashboardService) GetLowStockAlerts(ctx context.Context) ([]domain.LowStockSKU, error) {
	return s.repo.GetLowStockAlerts(ctx)
}
