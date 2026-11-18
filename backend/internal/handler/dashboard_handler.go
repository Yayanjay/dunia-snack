package handler

import (
	"net/http"
	"strconv"
	"time"

	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) RegisterRoutes(r chi.Router) {
	r.Get("/dashboard/summary", h.GetSummary)
	r.Get("/dashboard/best-sellers", h.GetBestSellers)
	r.Get("/dashboard/low-stock", h.GetLowStockAlerts)
}

func (h *DashboardHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	var from, to *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := parseDate(fromStr); err == nil {
			from = &t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := parseDate(toStr); err == nil {
			if len(toStr) == 10 {
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			to = &t
		}
	}

	summary, err := h.svc.GetSummary(r.Context(), from, to)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to get dashboard summary: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, "Dashboard summary calculated successfully", summary)
}

func (h *DashboardHandler) GetBestSellers(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	var from, to *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := parseDate(fromStr); err == nil {
			from = &t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := parseDate(toStr); err == nil {
			if len(toStr) == 10 {
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			to = &t
		}
	}

	items, err := h.svc.GetBestSellers(r.Context(), from, to, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to get best sellers: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, "Best sellers retrieved successfully", items)
}

func (h *DashboardHandler) GetLowStockAlerts(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.GetLowStockAlerts(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to get low stock alerts: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, "Low stock alerts retrieved successfully", items)
}
