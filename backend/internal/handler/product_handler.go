package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) RegisterRoutes(r chi.Router) {
	// Products
	r.Get("/products", h.ListProducts)
	r.Post("/products", h.CreateProduct)
	r.Get("/products/{id}", h.GetProduct)
	r.Patch("/products/{id}", h.UpdateProduct)
	r.Put("/products/{id}", h.UpdateProduct)
	r.Delete("/products/{id}", h.DeleteProduct)

	// Variants
	r.Get("/variants", h.ListVariants)
	r.Post("/variants", h.CreateVariant)
	r.Get("/variants/{id}", h.GetVariant)
	r.Patch("/variants/{id}", h.UpdateVariant)
	r.Put("/variants/{id}", h.UpdateVariant)
	r.Delete("/variants/{id}", h.DeleteVariant)
	r.Put("/variants/{id}/recipe", h.SetVariantRecipe)

	// Packaging Materials
	r.Get("/packaging-materials", h.ListPackagingMaterials)
	r.Post("/packaging-materials", h.CreatePackagingMaterial)
	r.Get("/packaging-materials/{id}", h.GetPackagingMaterial)
	r.Patch("/packaging-materials/{id}", h.UpdatePackagingMaterial)
	r.Put("/packaging-materials/{id}", h.UpdatePackagingMaterial)
	r.Delete("/packaging-materials/{id}", h.DeletePackagingMaterial)
}

// --- Products Handlers ---

func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") != "false"
	products, err := h.svc.ListProducts(r.Context(), activeOnly)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to list products", "INTERNAL_ERROR", err.Error())
		return
	}
	JSON(w, http.StatusOK, "Products retrieved successfully", products)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid product UUID", "INVALID_ID", nil)
		return
	}

	p, err := h.svc.GetProduct(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Product not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to get product", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Product retrieved", p)
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	p, err := h.svc.CreateProduct(r.Context(), req)
	if errors.Is(err, service.ErrInvalidPayload) {
		JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to create product", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusCreated, "Product created successfully", p)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid product UUID", "INVALID_ID", nil)
		return
	}

	var req domain.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	p, err := h.svc.UpdateProduct(r.Context(), id, req)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Product not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to update product", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Product updated successfully", p)
}

// --- Variants Handlers ---

func (h *ProductHandler) ListVariants(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") != "false"
	var productID *uuid.UUID

	if pIDStr := r.URL.Query().Get("product_id"); pIDStr != "" {
		parsed, err := uuid.Parse(pIDStr)
		if err == nil {
			productID = &parsed
		}
	}

	variants, err := h.svc.ListVariants(r.Context(), productID, activeOnly)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to list variants", "INTERNAL_ERROR", err.Error())
		return
	}
	JSON(w, http.StatusOK, "Variants retrieved successfully", variants)
}

func (h *ProductHandler) GetVariant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid variant UUID", "INVALID_ID", nil)
		return
	}

	v, err := h.svc.GetVariant(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Variant not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to get variant", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Variant retrieved", v)
}

func (h *ProductHandler) CreateVariant(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateVariantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	v, err := h.svc.CreateVariant(r.Context(), req)
	if errors.Is(err, service.ErrInvalidPayload) {
		JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		return
	}
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Associated product not found", "PRODUCT_NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to create variant", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusCreated, "Variant created successfully", v)
}

func (h *ProductHandler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid variant UUID", "INVALID_ID", nil)
		return
	}

	var req domain.UpdateVariantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	v, err := h.svc.UpdateVariant(r.Context(), id, req)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Variant not found", "NOT_FOUND", nil)
		return
	}
	if errors.Is(err, service.ErrInvalidPayload) {
		JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to update variant", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Variant updated successfully", v)
}

func (h *ProductHandler) SetVariantRecipe(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid variant UUID", "INVALID_ID", nil)
		return
	}

	var req struct {
		Recipe []domain.RecipeInput `json:"recipe"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	recipe, err := h.svc.SetVariantRecipe(r.Context(), id, req.Recipe)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Variant not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to set recipe", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Recipe updated successfully", recipe)
}

// --- Packaging Materials Handlers ---

func (h *ProductHandler) ListPackagingMaterials(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") != "false"
	materials, err := h.svc.ListPackagingMaterials(r.Context(), activeOnly)
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to list packaging materials", "INTERNAL_ERROR", err.Error())
		return
	}
	JSON(w, http.StatusOK, "Packaging materials retrieved successfully", materials)
}

func (h *ProductHandler) GetPackagingMaterial(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid packaging material UUID", "INVALID_ID", nil)
		return
	}

	m, err := h.svc.GetPackagingMaterial(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Packaging material not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to get packaging material", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Packaging material retrieved", m)
}

func (h *ProductHandler) CreatePackagingMaterial(w http.ResponseWriter, r *http.Request) {
	var req domain.CreatePackagingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	m, err := h.svc.CreatePackagingMaterial(r.Context(), req)
	if errors.Is(err, service.ErrInvalidPayload) {
		JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to create packaging material", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusCreated, "Packaging material created successfully", m)
}

func (h *ProductHandler) UpdatePackagingMaterial(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid packaging material UUID", "INVALID_ID", nil)
		return
	}

	var req domain.UpdatePackagingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON body", "BAD_REQUEST", err.Error())
		return
	}

	m, err := h.svc.UpdatePackagingMaterial(r.Context(), id, req)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Packaging material not found", "NOT_FOUND", nil)
		return
	}
	if errors.Is(err, service.ErrInvalidPayload) {
		JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to update packaging material", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Packaging material updated successfully", m)
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid product UUID", "INVALID_ID", nil)
		return
	}

	err = h.svc.DeleteProduct(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Product not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to delete product", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Product deleted successfully", map[string]bool{"deleted": true})
}

func (h *ProductHandler) DeleteVariant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid variant UUID", "INVALID_ID", nil)
		return
	}

	err = h.svc.DeleteVariant(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Variant not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to delete variant", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Variant deleted successfully", map[string]bool{"deleted": true})
}

func (h *ProductHandler) DeletePackagingMaterial(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid packaging material UUID", "INVALID_ID", nil)
		return
	}

	err = h.svc.DeletePackagingMaterial(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		JSONError(w, http.StatusNotFound, "Packaging material not found", "NOT_FOUND", nil)
		return
	}
	if err != nil {
		JSONError(w, http.StatusInternalServerError, "Failed to delete packaging material", "INTERNAL_ERROR", err.Error())
		return
	}

	JSON(w, http.StatusOK, "Packaging material deleted successfully", map[string]bool{"deleted": true})
}

