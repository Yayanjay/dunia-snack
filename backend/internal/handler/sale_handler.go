package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SaleHandler struct {
	svc *service.SaleService
}

func NewSaleHandler(svc *service.SaleService) *SaleHandler {
	return &SaleHandler{svc: svc}
}

func (h *SaleHandler) RegisterRoutes(r chi.Router) {
	r.Post("/sales", h.Checkout)
	r.Get("/sales", h.List)
	r.Get("/sales/{id}", h.GetByID)
	r.Post("/sales/{id}/void", h.Void)
}

func (h *SaleHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB payload limit
	var req domain.CreateSaleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request payload: "+err.Error())
		return
	}

	// Read idempotency key from header if not in body
	if req.IdempotencyKey == nil || *req.IdempotencyKey == "" {
		if headerKey := r.Header.Get("Idempotency-Key"); headerKey != "" {
			req.IdempotencyKey = &headerKey
		}
	}

	sale, err := h.svc.Checkout(r.Context(), &req)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientStock) {
			WriteError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, repository.ErrNoSaleItems) || errors.Is(err, repository.ErrInvalidPaymentMethod) {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "Checkout failed: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusCreated, "Sale completed successfully", sale)
}

func (h *SaleHandler) Void(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	saleID, err := uuid.Parse(idStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid sale ID format")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req domain.VoidSaleRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if req.Reason == "" {
		req.Reason = "Voided by user request"
	}

	err = h.svc.Void(r.Context(), saleID, req.Reason)
	if err != nil {
		if errors.Is(err, repository.ErrSaleNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, repository.ErrSaleAlreadyVoid) || errors.Is(err, repository.ErrVoidNotAllowedPastDay) {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "Void failed: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, "Sale voided and stock restored successfully", map[string]string{
		"sale_id": saleID.String(),
		"status":  "VOIDED",
		"reason":  req.Reason,
	})
}

func (h *SaleHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePagination(r)

	var from, to *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := parseDate(fromStr); err == nil {
			from = &t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := parseDate(toStr); err == nil {
			// Include the whole end day if date only
			if len(toStr) == 10 {
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			to = &t
		}
	}

	var isVoid *bool
	if isVoidStr := r.URL.Query().Get("is_void"); isVoidStr != "" {
		if b, err := strconv.ParseBool(isVoidStr); err == nil {
			isVoid = &b
		}
	}

	sales, total, err := h.svc.List(r.Context(), page, limit, from, to, isVoid)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list sales: "+err.Error())
		return
	}

	if sales == nil {
		sales = []domain.SalesTransaction{}
	}

	WritePaginated(w, http.StatusOK, "Sales retrieved successfully", sales, page, limit, total)
}

func (h *SaleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	saleID, err := uuid.Parse(idStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid sale ID format")
		return
	}

	sale, err := h.svc.GetByID(r.Context(), saleID)
	if err != nil {
		if errors.Is(err, repository.ErrSaleNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "Failed to get sale: "+err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, "Sale details retrieved successfully", sale)
}

func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}
