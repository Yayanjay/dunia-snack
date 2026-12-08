package service

import (
	"context"
	"strings"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
	"github.com/shopspring/decimal"
)

type RepackingService struct {
	repo *repository.RepackingRepository
}

func NewRepackingService(repo *repository.RepackingRepository) *RepackingService {
	return &RepackingService{repo: repo}
}

func (s *RepackingService) ExecuteRepackingBatch(ctx context.Context, req domain.CreateRepackingRequest) (*domain.RepackingBatch, error) {
	req.BulkPurchaseID = strings.TrimSpace(req.BulkPurchaseID)
	req.Notes = strings.TrimSpace(req.Notes)

	if req.BulkPurchaseID == "" {
		return nil, domain.ErrBadRequest("INVALID_BULK", "Lot karung wajib dipilih")
	}
	if req.WeightUsedGrams <= 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Berat bahan terpakai harus > 0 gram")
	}
	if req.WasteWeightGrams < 0 || req.OwnerTastingGrams < 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Remah dan icip tidak boleh negatif")
	}
	if req.WasteWeightGrams+req.OwnerTastingGrams >= req.WeightUsedGrams {
		return nil, domain.ErrUnprocessable("INVALID_YIELD", "Total remah dan icip tidak boleh >= berat bahan dipakai")
	}
	if len(req.Outputs) == 0 {
		return nil, domain.ErrBadRequest("EMPTY_OUTPUTS", "Minimal harus ada 1 varian pack hasil repacking")
	}

	filtered := make([]domain.RepackingOutputInput, 0, len(req.Outputs))
	seen := make(map[string]bool)
	for _, out := range req.Outputs {
		vid := strings.TrimSpace(out.VariantID)
		if vid == "" {
			return nil, domain.ErrBadRequest("INVALID_VARIANT", "Varian output tidak valid")
		}
		if out.UnitsProduced <= 0 {
			continue
		}
		if seen[vid] {
			return nil, domain.ErrBadRequest("DUPLICATE_VARIANT", "Varian output tidak boleh duplikat")
		}
		seen[vid] = true
		filtered = append(filtered, domain.RepackingOutputInput{
			VariantID:     vid,
			UnitsProduced: out.UnitsProduced,
		})
	}
	if len(filtered) == 0 {
		return nil, domain.ErrBadRequest("EMPTY_OUTPUTS", "Masukkan minimal 1 pack hasil repacking")
	}
	req.Outputs = filtered

	calcAdapter := func(
		weightUsed int64,
		wasteGrams int64,
		tastingGrams int64,
		costPerGram decimal.Decimal,
		inputs []repository.RepackVariantInput,
	) (*repository.RepackComputation, error) {
		svcInputs := make([]RepackOutputCalcInput, 0, len(inputs))
		for _, in := range inputs {
			svcInputs = append(svcInputs, RepackOutputCalcInput{
				VariantID:         in.VariantID,
				TargetWeightGrams: in.TargetWeightGrams,
				UnitsProduced:     in.UnitsProduced,
				PkgCostPerUnit:    in.PkgCostPerUnit,
			})
		}
		res, err := CalcRepackingBatch(weightUsed, wasteGrams, tastingGrams, costPerGram, svcInputs)
		if err != nil {
			return nil, err
		}
		out := &repository.RepackComputation{
			TastingCost:        res.TastingCost,
			TotalPackagingCost: res.TotalPackagingCost,
			TotalBatchCost:     res.TotalBatchCost,
			Outputs:            make([]repository.RepackComputedOutput, 0, len(res.Outputs)),
		}
		for _, r := range res.Outputs {
			out.Outputs = append(out.Outputs, repository.RepackComputedOutput{
				VariantID: r.VariantID,
				UnitHPP:   r.UnitHPP,
			})
		}
		return out, nil
	}

	return s.repo.ExecuteRepackingBatch(ctx, req, calcAdapter, CalcWeightedAvgHPP)
}

func (s *RepackingService) ListRepackingBatches(ctx context.Context, limit int) ([]domain.RepackingBatch, error) {
	return s.repo.ListRepackingBatches(ctx, limit)
}
