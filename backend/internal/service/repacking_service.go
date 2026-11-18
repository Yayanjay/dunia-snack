package service

import (
	"context"
	"errors"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
)

type RepackingService struct {
	repo *repository.RepackingRepository
}

func NewRepackingService(repo *repository.RepackingRepository) *RepackingService {
	return &RepackingService{repo: repo}
}

func (s *RepackingService) ExecuteRepackingBatch(ctx context.Context, req *domain.CreateRepackingRequest) (*domain.RepackingBatchResult, error) {
	if req.GetBulkLotID() == uuid.Nil {
		return nil, errors.New("bulk_lot_id or bulk_purchase_id is required")
	}
	if len(req.Outputs) == 0 {
		return nil, errors.New("at least one output variant is required")
	}

	return s.repo.ExecuteRepackingBatch(ctx, req)
}

func (s *RepackingService) ListBatches(ctx context.Context, page, limit int) ([]domain.RepackingBatch, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.ListBatches(ctx, page, limit)
}
