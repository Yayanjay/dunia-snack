package handler

import (
	"net/http"
	"strconv"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type OpnameHandler struct {
	svc *service.OpnameService
}

func NewOpnameHandler(svc *service.OpnameService) *OpnameHandler {
	return &OpnameHandler{svc: svc}
}

func (h *OpnameHandler) RegisterRoutes(r chi.Router) {
	r.Get("/opnames", h.ListOpnames)
	r.Post("/opnames", h.ExecuteOpname)
}

func (h *OpnameHandler) ListOpnames(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.svc.ListOpnames(r.Context(), limit)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Riwayat tutup meja", items)
}

func (h *OpnameHandler) ExecuteOpname(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateOpnameRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	opname, err := h.svc.ExecuteOpname(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Tutup meja & rekonsiliasi kejujuran berhasil", opname)
}
