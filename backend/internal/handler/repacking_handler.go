package handler

import (
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type RepackingHandler struct {
	svc *service.RepackingService
}

func NewRepackingHandler(svc *service.RepackingService) *RepackingHandler {
	return &RepackingHandler{svc: svc}
}

func (h *RepackingHandler) RegisterRoutes(r chi.Router) {
	r.Get("/repackaging", h.ListBatches)
	r.Post("/repackaging", h.ExecuteBatch)
}

func (h *RepackingHandler) ListBatches(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.svc.ListRepackingBatches(r.Context(), limit)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Riwayat sesi repacking", items)
}

func (h *RepackingHandler) ExecuteBatch(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateRepackingRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	batch, err := h.svc.ExecuteRepackingBatch(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Sesi repacking berhasil disimpan", batch)
}
