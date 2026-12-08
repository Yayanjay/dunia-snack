package handler

import (
	"net/http"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type ProcurementHandler struct {
	svc *service.ProcurementService
}

func NewProcurementHandler(svc *service.ProcurementService) *ProcurementHandler {
	return &ProcurementHandler{svc: svc}
}

func (h *ProcurementHandler) RegisterRoutes(r chi.Router) {
	r.Get("/bulk-purchases", h.ListBulkPurchases)
	r.Post("/bulk-purchases", h.CreateBulkPurchase)

	r.Get("/packaging-purchases", h.ListPackagingPurchases)
	r.Post("/packaging-purchases", h.CreatePackagingPurchase)
}

func (h *ProcurementHandler) ListBulkPurchases(w http.ResponseWriter, r *http.Request) {
	onlyActive := r.URL.Query().Get("active") == "true"
	items, err := h.svc.ListBulkPurchases(r.Context(), onlyActive)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Daftar karung curah", items)
}

func (h *ProcurementHandler) CreateBulkPurchase(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateBulkPurchaseRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.CreateBulkPurchase(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Lot kulakan karung berhasil dicatat", item)
}

func (h *ProcurementHandler) ListPackagingPurchases(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListPackagingPurchases(r.Context())
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Riwayat kulakan kemasan", items)
}

func (h *ProcurementHandler) CreatePackagingPurchase(w http.ResponseWriter, r *http.Request) {
	var req domain.CreatePackagingPurchaseRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.CreatePackagingPurchase(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Restok bahan kemasan dicatat", item)
}
