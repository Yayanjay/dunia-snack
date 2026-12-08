package service

import (
	"context"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type SaleService struct {
	repo *repository.SaleRepository
}

func NewSaleService(repo *repository.SaleRepository) *SaleService {
	return &SaleService{repo: repo}
}

func (s *SaleService) CreateSale(ctx context.Context, req domain.CreateSaleRequest) (*domain.Sale, error) {
	req.SaleChannel = strings.ToUpper(strings.TrimSpace(req.SaleChannel))
	if req.SaleChannel == "" {
		req.SaleChannel = "DIRECT"
	}
	if req.SaleChannel != "DIRECT" && req.SaleChannel != "HONESTY_BOX" {
		return nil, domain.ErrBadRequest("INVALID_CHANNEL", "Channel harus DIRECT atau HONESTY_BOX")
	}

	req.PaymentMethod = strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if req.PaymentMethod != "CASH" && req.PaymentMethod != "QRIS" && req.PaymentMethod != "TRANSFER" {
		return nil, domain.ErrBadRequest("INVALID_PAYMENT", "Metode pembayaran harus CASH, QRIS, atau TRANSFER")
	}

	req.Notes = strings.TrimSpace(req.Notes)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)

	if len(req.Items) == 0 {
		return nil, domain.ErrBadRequest("EMPTY_CART", "Keranjang penjualan kosong")
	}

	merged := make(map[string]int64)
	order := make([]string, 0, len(req.Items))
	for _, it := range req.Items {
		vid := strings.TrimSpace(it.VariantID)
		if vid == "" {
			return nil, domain.ErrBadRequest("INVALID_VARIANT", "Varian ID tidak boleh kosong")
		}
		if it.Quantity <= 0 {
			return nil, domain.ErrBadRequest("INVALID_QTY", "Jumlah beli harus minimal 1 pack")
		}
		if _, exists := merged[vid]; !exists {
			order = append(order, vid)
		}
		merged[vid] += it.Quantity
	}

	items := make([]domain.SaleItemInput, 0, len(order))
	for _, vid := range order {
		items = append(items, domain.SaleItemInput{VariantID: vid, Quantity: merged[vid]})
	}
	req.Items = items

	return s.repo.CreateSale(ctx, req)
}

func (s *SaleService) VoidSale(ctx context.Context, saleID string, req domain.VoidSaleRequest) (*domain.Sale, error) {
	saleID = strings.TrimSpace(saleID)
	if saleID == "" {
		return nil, domain.ErrBadRequest("INVALID_SALE_ID", "ID transaksi wajib diisi")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Dibatalkan owner"
	}
	return s.repo.VoidSale(ctx, saleID, reason)
}

func (s *SaleService) ListSales(ctx context.Context, from, to string, tzOffsetMin, limit int) ([]domain.Sale, error) {
	var fromTS, toTS string
	if strings.TrimSpace(from) != "" || strings.TrimSpace(to) != "" {
		fTS, tTS, _, _, err := ResolveDateWindow(from, to, tzOffsetMin)
		if err != nil {
			return nil, err
		}
		fromTS = fTS
		toTS = tTS
	}
	return s.repo.ListSales(ctx, fromTS, toTS, limit)
}

func (s *SaleService) CreateQuickAdjustment(ctx context.Context, req domain.CreateAdjustmentRequest) (*domain.StockAdjustment, error) {
	req.VariantID = strings.TrimSpace(req.VariantID)
	req.AdjustmentType = strings.ToUpper(strings.TrimSpace(req.AdjustmentType))
	req.Notes = strings.TrimSpace(req.Notes)

	if req.VariantID == "" {
		return nil, domain.ErrBadRequest("INVALID_VARIANT", "Varian wajib dipilih")
	}
	if req.AdjustmentType != "OWNER_CONSUMPTION" && req.AdjustmentType != "WASTE_DAMAGE" {
		return nil, domain.ErrBadRequest("INVALID_TYPE", "Tipe harus OWNER_CONSUMPTION atau WASTE_DAMAGE")
	}
	if req.Quantity <= 0 {
		return nil, domain.ErrBadRequest("INVALID_QTY", "Jumlah pack harus > 0")
	}
	if req.Notes == "" {
		if req.AdjustmentType == "OWNER_CONSUMPTION" {
			req.Notes = "Ngemil owner"
		} else {
			req.Notes = "Kemasan rusak / bocor"
		}
	}

	return s.repo.CreateQuickAdjustment(ctx, req)
}

func (s *SaleService) ListAdjustments(ctx context.Context, limit int) ([]domain.StockAdjustment, error) {
	return s.repo.ListAdjustments(ctx, limit)
}
