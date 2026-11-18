package service

import (
	"context"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) CreateAdjustment(ctx context.Context, req *domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error) {
	return s.repo.CreateAdjustment(ctx, req)
}

func (s *InventoryService) ListAdjustments(ctx context.Context, page, limit int, adjType *domain.AdjustmentType) ([]domain.StockAdjustment, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.ListAdjustments(ctx, page, limit, adjType)
}

func (s *InventoryService) CreateOpname(ctx context.Context, req *domain.CreateStockOpnameRequest) (*domain.StockOpname, error) {
	return s.repo.CreateOpname(ctx, req)
}

func (s *InventoryService) ListOpnames(ctx context.Context, page, limit int) ([]domain.StockOpname, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.ListOpnames(ctx, page, limit)
}
