package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type BulkPurchaseHandler struct {
	svc *service.BulkPurchaseService
}

func NewBulkPurchaseHandler(svc *service.BulkPurchaseService) *BulkPurchaseHandler {
	return &BulkPurchaseHandler{svc: svc}
}

func (h *BulkPurchaseHandler) RegisterRoutes(r chi.Router) {
	r.Get("/bulk-purchases", h.ListBulkPurchases)
	r.Post("/bulk-purchases", h.CreateBulkPurchase)
	r.Get("/bulk-purchases/{id}", h.GetBulkPurchase)
}

func (h *BulkPurchaseHandler) CreateBulkPurchase(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateBulkPurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON payload", "BAD_REQUEST", err.Error())
		return
	}

	lot, err := h.svc.CreateBulkPurchase(r.Context(), &req)
	if err != nil {
		JSONError(w, http.StatusBadRequest, err.Error(), "CREATE_BULK_PURCHASE_FAILED", nil)
		return
	}

	JSON(w, http.StatusCreated, "Bulk purchase lot recorded successfully", lot)
}

func (h *BulkPurchaseHandler) ListBulkPurchases(w http.ResponseWriter, r *http.Request) {
	availableOnly := r.URL.Query().Get("available_only") == "true"

	var productID *uuid.UUID
	if prodStr := r.URL.Query().Get("product_id"); prodStr != "" {
		if id, err := uuid.Parse(prodStr); err == nil {
			productID = &id
		}
	} else if snackStr := r.URL.Query().Get("snack_id"); snackStr != "" {
		if id, err := uuid.Parse(snackStr); err == nil {
			productID = &id
		}
	}

	page := 1
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}

	limit := 20
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}

	lots, totalCount, err := h.svc.ListBulkPurchases(r.Context(), availableOnly, productID, page, limit)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to list bulk purchase lots", "INTERNAL_ERROR", err.Error())
		return
	}

	JSONPaginated(w, http.StatusOK, "Bulk purchase lots retrieved successfully", lots, page, limit, totalCount)
}

func (h *BulkPurchaseHandler) GetBulkPurchase(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid UUID format", "INVALID_ID", nil)
		return
	}

	lot, err := h.svc.GetBulkPurchaseByID(r.Context(), id)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to get bulk purchase lot", "INTERNAL_ERROR", err.Error())
		return
	}
	if lot == nil {
		JSONError(w, http.StatusNotFound, "Bulk purchase lot not found", "NOT_FOUND", nil)
		return
	}

	JSON(w, http.StatusOK, "Bulk purchase lot retrieved successfully", lot)
}
