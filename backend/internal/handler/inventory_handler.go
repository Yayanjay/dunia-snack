package handler

import (
	"encoding/json"
	"net/http"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

func (h *InventoryHandler) RegisterRoutes(r chi.Router) {
	r.Post("/stock-adjustments", h.CreateAdjustment)
	r.Get("/stock-adjustments", h.ListAdjustments)
	r.Post("/stock-opnames", h.CreateOpname)
	r.Get("/stock-opnames", h.ListOpnames)
}

func (h *InventoryHandler) CreateAdjustment(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req domain.CreateAdjustmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request payload: "+err.Error())
		return
	}

	adj, err := h.svc.CreateAdjustment(r.Context(), &req)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	WriteJSON(w, http.StatusCreated, "Stock adjustment recorded successfully", adj)
}

func (h *InventoryHandler) ListAdjustments(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePagination(r)

	var adjType *domain.AdjustmentType
	if typeStr := r.URL.Query().Get("type"); typeStr != "" {
		t := domain.AdjustmentType(typeStr)
		adjType = &t
	}

	adjs, total, err := h.svc.ListAdjustments(r.Context(), page, limit, adjType)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list adjustments: "+err.Error())
		return
	}

	if adjs == nil {
		adjs = []domain.StockAdjustment{}
	}

	WritePaginated(w, http.StatusOK, "Stock adjustments retrieved successfully", adjs, page, limit, total)
}

func (h *InventoryHandler) CreateOpname(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req domain.CreateStockOpnameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request payload: "+err.Error())
		return
	}

	opname, err := h.svc.CreateOpname(r.Context(), &req)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	WriteJSON(w, http.StatusCreated, "Stock opname audit reconciled successfully", opname)
}

func (h *InventoryHandler) ListOpnames(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePagination(r)

	opnames, total, err := h.svc.ListOpnames(r.Context(), page, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list stock opnames: "+err.Error())
		return
	}

	if opnames == nil {
		opnames = []domain.StockOpname{}
	}

	WritePaginated(w, http.StatusOK, "Stock opname history retrieved successfully", opnames, page, limit, total)
}
