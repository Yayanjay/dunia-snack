package handler

import (
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type SaleHandler struct {
	svc *service.SaleService
}

func NewSaleHandler(svc *service.SaleService) *SaleHandler {
	return &SaleHandler{svc: svc}
}

func (h *SaleHandler) RegisterRoutes(r chi.Router) {
	r.Get("/sales", h.ListSales)
	r.Post("/sales", h.CreateSale)
	r.Post("/sales/{id}/void", h.VoidSale)

	r.Get("/adjustments", h.ListAdjustments)
	r.Post("/adjustments", h.CreateQuickAdjustment)
}

func (h *SaleHandler) ListSales(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	tzOffset, _ := strconv.Atoi(q.Get("tz_offset"))
	sales, err := h.svc.ListSales(r.Context(), q.Get("from"), q.Get("to"), tzOffset, limit)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Riwayat penjualan", sales)
}

func (h *SaleHandler) CreateSale(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateSaleRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = r.Header.Get("X-Idempotency-Key")
	}
	sale, err := h.svc.CreateSale(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Penjualan berhasil dicatat", sale)
}

func (h *SaleHandler) VoidSale(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req domain.VoidSaleRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := DecodeJSON(w, r, &req); err != nil {
			HandleError(w, err)
			return
		}
	}
	sale, err := h.svc.VoidSale(r.Context(), id, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Transaksi berhasil dibatalkan (VOID)", sale)
}

func (h *SaleHandler) ListAdjustments(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	adjs, err := h.svc.ListAdjustments(r.Context(), limit)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Riwayat penyesuaian stok", adjs)
}

func (h *SaleHandler) CreateQuickAdjustment(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateAdjustmentRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	adj, err := h.svc.CreateQuickAdjustment(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Penyesuaian stok berhasil dicatat", adj)
}
