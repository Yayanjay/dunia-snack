package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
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
	// Support both /repacking and /repackaging aliases
	r.Post("/repacking", h.ExecuteRepackingBatch)
	r.Get("/repacking", h.ListBatches)
	r.Post("/repackaging", h.ExecuteRepackingBatch)
	r.Get("/repackaging", h.ListBatches)
}

func (h *RepackingHandler) ExecuteRepackingBatch(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateRepackingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON payload", "BAD_REQUEST", err.Error())
		return
	}

	result, err := h.svc.ExecuteRepackingBatch(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrBulkLotNotFound), errors.Is(err, repository.ErrVariantNotFound):
			JSONError(w, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
		case errors.Is(err, repository.ErrInsufficientBulkWeight),
			errors.Is(err, repository.ErrInsufficientPackagingStock),
			errors.Is(err, repository.ErrVariantInactive):
			JSONError(w, http.StatusConflict, err.Error(), "CONFLICT", nil)
		case errors.Is(err, repository.ErrInvalidWeightAllocation),
			errors.Is(err, repository.ErrVariantProductMismatch),
			errors.Is(err, repository.ErrNoOutputsProvided):
			JSONError(w, http.StatusBadRequest, err.Error(), "BAD_REQUEST", nil)
		default:
			JSONError(w, http.StatusInternalServerError, "Repackaging batch execution failed", "INTERNAL_ERROR", err.Error())
		}
		return
	}

	JSON(w, http.StatusCreated, "Repackaging batch executed and HPP calculated successfully", result)
}

func (h *RepackingHandler) ListBatches(w http.ResponseWriter, r *http.Request) {
	page := 1
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}

	limit := 20
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}

	batches, totalCount, err := h.svc.ListBatches(r.Context(), page, limit)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to list repacking batches", "INTERNAL_ERROR", err.Error())
		return
	}

	JSONPaginated(w, http.StatusOK, "Repackaging batches retrieved successfully", batches, page, limit, totalCount)
}
