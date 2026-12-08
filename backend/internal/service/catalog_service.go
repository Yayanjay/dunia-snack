package service

import (
	"context"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
)

type CatalogService struct {
	repo *repository.CatalogRepository
}

func NewCatalogService(repo *repository.CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) ListProducts(ctx context.Context) ([]domain.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *CatalogService) CreateProduct(ctx context.Context, req domain.CreateProductRequest) (*domain.Product, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	req.Notes = strings.TrimSpace(req.Notes)
	if req.Name == "" {
		return nil, domain.ErrBadRequest("INVALID_NAME", "Nama produk snack wajib diisi")
	}
	if req.Category == "" {
		req.Category = "Umum"
	}
	return s.repo.CreateProduct(ctx, req)
}

func (s *CatalogService) UpdateProduct(ctx context.Context, id string, req domain.UpdateProductRequest) (*domain.Product, error) {
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, domain.ErrBadRequest("INVALID_NAME", "Nama produk tidak boleh kosong")
	}
	if req.Category != nil && strings.TrimSpace(*req.Category) == "" {
		return nil, domain.ErrBadRequest("INVALID_CATEGORY", "Kategori tidak boleh kosong")
	}
	return s.repo.UpdateProduct(ctx, id, req)
}

func (s *CatalogService) DeleteProduct(ctx context.Context, id string) error {
	return s.repo.DeleteProduct(ctx, id)
}

func (s *CatalogService) ListVariants(ctx context.Context) ([]domain.ProductVariant, error) {
	return s.repo.ListVariants(ctx)
}

func (s *CatalogService) CreateVariant(ctx context.Context, req domain.CreateVariantRequest) (*domain.ProductVariant, error) {
	req.ProductID = strings.TrimSpace(req.ProductID)
	req.Label = strings.TrimSpace(req.Label)
	if req.ProductID == "" {
		return nil, domain.ErrBadRequest("INVALID_PRODUCT", "Product ID wajib dipilih")
	}
	if req.Label == "" {
		return nil, domain.ErrBadRequest("INVALID_LABEL", "Label varian wajib diisi (mis. Small 50g)")
	}
	if req.TargetWeightGrams <= 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Target berat gramasi harus > 0")
	}
	if req.SellingPrice <= 0 {
		return nil, domain.ErrBadRequest("INVALID_PRICE", "Harga jual harus > Rp 0")
	}
	if req.MinStockAlert < 0 {
		return nil, domain.ErrBadRequest("INVALID_ALERT", "Batas stok tipis tidak boleh negatif")
	}
	deduped, err := normalizeBOM(req.BOM)
	if err != nil {
		return nil, err
	}
	req.BOM = deduped
	return s.repo.CreateVariant(ctx, req)
}

func (s *CatalogService) UpdateVariant(ctx context.Context, id string, req domain.UpdateVariantRequest) (*domain.ProductVariant, error) {
	if req.Label != nil && strings.TrimSpace(*req.Label) == "" {
		return nil, domain.ErrBadRequest("INVALID_LABEL", "Label varian tidak boleh kosong")
	}
	if req.TargetWeightGrams != nil && *req.TargetWeightGrams <= 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Target berat harus > 0 gram")
	}
	if req.SellingPrice != nil && *req.SellingPrice <= 0 {
		return nil, domain.ErrBadRequest("INVALID_PRICE", "Harga jual harus > Rp 0")
	}
	if req.MinStockAlert != nil && *req.MinStockAlert < 0 {
		return nil, domain.ErrBadRequest("INVALID_ALERT", "Batas stok tipis tidak boleh negatif")
	}
	if req.BOM != nil {
		deduped, err := normalizeBOM(*req.BOM)
		if err != nil {
			return nil, err
		}
		req.BOM = &deduped
	}
	return s.repo.UpdateVariant(ctx, id, req)
}

func (s *CatalogService) DeleteVariant(ctx context.Context, id string) error {
	return s.repo.DeleteVariant(ctx, id)
}

func (s *CatalogService) ListMaterials(ctx context.Context) ([]domain.PackagingMaterial, error) {
	return s.repo.ListMaterials(ctx)
}

func (s *CatalogService) CreateMaterial(ctx context.Context, req domain.CreatePackagingMaterialRequest) (*domain.PackagingMaterial, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Unit = strings.TrimSpace(req.Unit)
	if req.Name == "" {
		return nil, domain.ErrBadRequest("INVALID_NAME", "Nama bahan kemasan wajib diisi")
	}
	if req.Unit == "" {
		req.Unit = "pcs"
	}
	if req.MinStockAlert < 0 {
		return nil, domain.ErrBadRequest("INVALID_ALERT", "Batas alert stok tidak boleh negatif")
	}
	return s.repo.CreateMaterial(ctx, req)
}

func (s *CatalogService) UpdateMaterial(ctx context.Context, id string, req domain.UpdatePackagingMaterialRequest) (*domain.PackagingMaterial, error) {
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, domain.ErrBadRequest("INVALID_NAME", "Nama bahan kemasan tidak boleh kosong")
	}
	if req.Unit != nil && strings.TrimSpace(*req.Unit) == "" {
		return nil, domain.ErrBadRequest("INVALID_UNIT", "Satuan tidak boleh kosong")
	}
	if req.MinStockAlert != nil && *req.MinStockAlert < 0 {
		return nil, domain.ErrBadRequest("INVALID_ALERT", "Batas alert stok tidak boleh negatif")
	}
	return s.repo.UpdateMaterial(ctx, id, req)
}

func (s *CatalogService) DeleteMaterial(ctx context.Context, id string) error {
	return s.repo.DeleteMaterial(ctx, id)
}

func normalizeBOM(items []domain.BOMInput) ([]domain.BOMInput, error) {
	merged := make(map[string]int64)
	order := make([]string, 0, len(items))
	for _, b := range items {
		mid := strings.TrimSpace(b.MaterialID)
		if mid == "" {
			return nil, domain.ErrBadRequest("INVALID_BOM", "Material ID pada resep kemasan wajib diisi")
		}
		if b.Quantity <= 0 {
			return nil, domain.ErrBadRequest("INVALID_BOM_QTY", "Jumlah bahan pada resep kemasan harus > 0")
		}
		if _, exists := merged[mid]; !exists {
			order = append(order, mid)
		}
		merged[mid] += b.Quantity
	}
	out := make([]domain.BOMInput, 0, len(order))
	for _, mid := range order {
		out = append(out, domain.BOMInput{MaterialID: mid, Quantity: merged[mid]})
	}
	return out, nil
}
