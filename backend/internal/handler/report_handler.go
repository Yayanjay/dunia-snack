package handler

import (
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type ReportHandler struct {
	svc *service.ReportService
}

func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) RegisterRoutes(r chi.Router) {
	r.Get("/reports/summary", h.GetSummary)
}

func (h *ReportHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tzOffset, _ := strconv.Atoi(q.Get("tz_offset"))
	summary, err := h.svc.GetSummary(r.Context(), q.Get("from"), q.Get("to"), tzOffset)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Ringkasan keuangan & stok", summary)
}
