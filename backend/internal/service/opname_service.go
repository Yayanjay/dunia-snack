package service

import (
	"context"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type OpnameService struct {
	repo *repository.OpnameRepository
}

func NewOpnameService(repo *repository.OpnameRepository) *OpnameService {
	return &OpnameService{repo: repo}
}

func (s *OpnameService) ExecuteOpname(ctx context.Context, req domain.CreateOpnameRequest) (*domain.StockOpname, error) {
	req.PaymentMethod = strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if req.PaymentMethod == "" {
		req.PaymentMethod = "CASH"
	}
	if req.PaymentMethod != "CASH" && req.PaymentMethod != "QRIS" && req.PaymentMethod != "TRANSFER" {
		return nil, domain.ErrBadRequest("INVALID_PAYMENT", "Metode bayar kejujuran harus CASH, QRIS, atau TRANSFER")
	}
	req.Notes = strings.TrimSpace(req.Notes)

	if len(req.Items) == 0 {
		return nil, domain.ErrBadRequest("EMPTY_OPNAME", "Daftar hitungan fisik opname tidak boleh kosong")
	}
	for i := range req.Items {
		req.Items[i].VariantID = strings.TrimSpace(req.Items[i].VariantID)
		if req.Items[i].VariantID == "" {
			return nil, domain.ErrBadRequest("INVALID_VARIANT", "Varian ID opname tidak valid")
		}
	}
	return s.repo.ExecuteOpname(ctx, req)
}

func (s *OpnameService) ListOpnames(ctx context.Context, limit int) ([]domain.StockOpname, error) {
	return s.repo.ListOpnames(ctx, limit)
}
