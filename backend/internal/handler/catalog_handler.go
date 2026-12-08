package handler

import (
	"net/http"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type CatalogHandler struct {
	svc *service.CatalogService
}

func NewCatalogHandler(svc *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

func (h *CatalogHandler) RegisterRoutes(r chi.Router) {
	r.Get("/products", h.ListProducts)
	r.Post("/products", h.CreateProduct)
	r.Patch("/products/{id}", h.UpdateProduct)
	r.Delete("/products/{id}", h.DeleteProduct)

	r.Get("/variants", h.ListVariants)
	r.Post("/variants", h.CreateVariant)
	r.Patch("/variants/{id}", h.UpdateVariant)
	r.Delete("/variants/{id}", h.DeleteVariant)

	r.Get("/packaging-materials", h.ListMaterials)
	r.Post("/packaging-materials", h.CreateMaterial)
	r.Patch("/packaging-materials/{id}", h.UpdateMaterial)
	r.Delete("/packaging-materials/{id}", h.DeleteMaterial)
}

func (h *CatalogHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListProducts(r.Context())
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Daftar produk snack", items)
}

func (h *CatalogHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateProductRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.CreateProduct(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Produk berhasil dibuat", item)
}

func (h *CatalogHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req domain.UpdateProductRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.UpdateProduct(r.Context(), id, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Produk diperbarui", item)
}

func (h *CatalogHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteProduct(r.Context(), id); err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Produk dinonaktifkan", map[string]bool{"deleted": true})
}

func (h *CatalogHandler) ListVariants(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListVariants(r.Context())
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Daftar varian produk", items)
}

func (h *CatalogHandler) CreateVariant(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateVariantRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.CreateVariant(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Varian berhasil ditambahkan", item)
}

func (h *CatalogHandler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req domain.UpdateVariantRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.UpdateVariant(r.Context(), id, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Varian dan resep BOM diperbarui", item)
}

func (h *CatalogHandler) DeleteVariant(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteVariant(r.Context(), id); err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Varian dinonaktifkan", map[string]bool{"deleted": true})
}

func (h *CatalogHandler) ListMaterials(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListMaterials(r.Context())
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Daftar bahan kemasan", items)
}

func (h *CatalogHandler) CreateMaterial(w http.ResponseWriter, r *http.Request) {
	var req domain.CreatePackagingMaterialRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.CreateMaterial(r.Context(), req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusCreated, "Bahan kemasan ditambahkan", item)
}

func (h *CatalogHandler) UpdateMaterial(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req domain.UpdatePackagingMaterialRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}
	item, err := h.svc.UpdateMaterial(r.Context(), id, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Bahan kemasan diperbarui", item)
}

func (h *CatalogHandler) DeleteMaterial(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteMaterial(r.Context(), id); err != nil {
		HandleError(w, err)
		return
	}
	JSON(w, http.StatusOK, "Bahan kemasan dinonaktifkan", map[string]bool{"deleted": true})
}
