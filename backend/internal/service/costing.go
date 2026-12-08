package service

import (
	"dunia-snack-erp/backend/internal/domain"
	"github.com/shopspring/decimal"
)

// CalcBulkPurchase computes unified multi-pack gross weight, total cost, and exact 6-decimal cost per gram.
func CalcBulkPurchase(packWeightGrams, packQty, unitPackPrice, shippingCost int64) (grossWeight int64, totalCost int64, costPerGram decimal.Decimal, err error) {
	if packWeightGrams <= 0 {
		return 0, 0, decimal.Zero, domain.ErrBadRequest("INVALID_WEIGHT", "Berat per kemasan harus lebih dari 0 gram")
	}
	if packQty <= 0 {
		return 0, 0, decimal.Zero, domain.ErrBadRequest("INVALID_QTY", "Jumlah kemasan minimal 1 bungkus")
	}
	if unitPackPrice < 0 || shippingCost < 0 {
		return 0, 0, decimal.Zero, domain.ErrBadRequest("INVALID_COST", "Harga dan ongkir tidak boleh negatif")
	}

	grossWeight = packWeightGrams * packQty
	totalCost = (unitPackPrice * packQty) + shippingCost
	if totalCost <= 0 {
		return 0, 0, decimal.Zero, domain.ErrBadRequest("INVALID_COST", "Total biaya kulakan harus lebih dari Rp 0")
	}

	costPerGram = decimal.NewFromInt(totalCost).DivRound(decimal.NewFromInt(grossWeight), 6)
	return grossWeight, totalCost, costPerGram, nil
}

// CalcPackagingWeightedAvg computes new stock, per-purchase unit cost, and weighted average cost (2 decimals).
func CalcPackagingWeightedAvg(oldStock int64, oldAvg decimal.Decimal, qtyAdded, totalCost int64) (newStock int64, unitCost decimal.Decimal, newAvg decimal.Decimal, err error) {
	if qtyAdded <= 0 {
		return 0, decimal.Zero, decimal.Zero, domain.ErrBadRequest("INVALID_QTY", "Jumlah bahan kemasan yang dibeli harus > 0")
	}
	if totalCost < 0 || oldStock < 0 {
		return 0, decimal.Zero, decimal.Zero, domain.ErrBadRequest("INVALID_COST", "Stok dan biaya tidak boleh negatif")
	}

	newStock = oldStock + qtyAdded
	qtyDec := decimal.NewFromInt(qtyAdded)
	totalDec := decimal.NewFromInt(totalCost)

	unitCost = totalDec.DivRound(qtyDec, 2)
	oldVal := oldAvg.Mul(decimal.NewFromInt(oldStock))
	newAvg = oldVal.Add(totalDec).DivRound(decimal.NewFromInt(newStock), 2)
	return newStock, unitCost, newAvg, nil
}

type RepackOutputCalcInput struct {
	VariantID         string
	TargetWeightGrams int64
	UnitsProduced     int64
	PkgCostPerUnit    decimal.Decimal
}

type RepackOutputCalcResult struct {
	VariantID string
	UnitHPP   int64
}

type RepackCalcResult struct {
	TastingCost        int64
	TotalPackagingCost int64
	TotalBatchCost     int64
	Outputs            []RepackOutputCalcResult
}

// CalcRepackingBatch computes atomic weight-proportional HPP across output variants.
// Waste/remah remains inside allocatable snack cost so it is absorbed into HPP without double counting.
// Owner tasting is carved out at raw cost_per_gram so it can be booked as OWNER_CONSUMPTION.
func CalcRepackingBatch(weightUsed, wasteGrams, tastingGrams int64, costPerGram decimal.Decimal, outputs []RepackOutputCalcInput) (*RepackCalcResult, error) {
	if weightUsed <= 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Berat bahan curah yang dipakai harus > 0 gram")
	}
	if wasteGrams < 0 || tastingGrams < 0 {
		return nil, domain.ErrBadRequest("INVALID_WEIGHT", "Berat waste dan icip tidak boleh negatif")
	}
	if wasteGrams+tastingGrams >= weightUsed {
		return nil, domain.ErrUnprocessable("INVALID_YIELD", "Total remah dan icip tidak boleh melebihi atau sama dengan berat bahan dipakai")
	}
	if len(outputs) == 0 {
		return nil, domain.ErrBadRequest("EMPTY_OUTPUTS", "Minimal harus ada 1 varian pack hasil repacking")
	}

	var totalTargetWeight int64
	seen := make(map[string]bool, len(outputs))
	for _, out := range outputs {
		if out.UnitsProduced <= 0 {
			return nil, domain.ErrBadRequest("INVALID_UNITS", "Jumlah pack hasil repacking harus > 0")
		}
		if out.TargetWeightGrams <= 0 {
			return nil, domain.ErrBadRequest("INVALID_VARIANT", "Target berat varian harus > 0 gram")
		}
		if seen[out.VariantID] {
			return nil, domain.ErrBadRequest("DUPLICATE_VARIANT", "Varian duplikat dalam satu batch repacking")
		}
		seen[out.VariantID] = true
		totalTargetWeight += out.UnitsProduced * out.TargetWeightGrams
	}

	tastingCost := costPerGram.Mul(decimal.NewFromInt(tastingGrams)).Round(0).IntPart()
	allocatableGrams := weightUsed - tastingGrams
	allocatableSnackCost := costPerGram.Mul(decimal.NewFromInt(allocatableGrams))
	totalWeightDec := decimal.NewFromInt(totalTargetWeight)

	results := make([]RepackOutputCalcResult, 0, len(outputs))
	totalPkgCostDec := decimal.Zero

	for _, out := range outputs {
		unitsDec := decimal.NewFromInt(out.UnitsProduced)
		outWeightDec := decimal.NewFromInt(out.UnitsProduced * out.TargetWeightGrams)
		share := outWeightDec.Div(totalWeightDec)

		snackAllocated := allocatableSnackCost.Mul(share)
		snackPerUnit := snackAllocated.Div(unitsDec)
		unitHpp := snackPerUnit.Add(out.PkgCostPerUnit).Round(0).IntPart()

		results = append(results, RepackOutputCalcResult{
			VariantID: out.VariantID,
			UnitHPP:   unitHpp,
		})
		totalPkgCostDec = totalPkgCostDec.Add(out.PkgCostPerUnit.Mul(unitsDec))
	}

	totalPkgCost := totalPkgCostDec.Round(0).IntPart()
	totalBatchCost := allocatableSnackCost.Round(0).IntPart() + totalPkgCost

	return &RepackCalcResult{
		TastingCost:        tastingCost,
		TotalPackagingCost: totalPkgCost,
		TotalBatchCost:     totalBatchCost,
		Outputs:            results,
	}, nil
}

// CalcWeightedAvgHPP computes rounded integer weighted average HPP after adding repacked packs.
func CalcWeightedAvgHPP(oldStock, oldHppAvg, unitsProduced, unitHpp int64) int64 {
	if unitsProduced <= 0 {
		return oldHppAvg
	}
	if oldStock <= 0 {
		return unitHpp
	}
	oldVal := decimal.NewFromInt(oldStock).Mul(decimal.NewFromInt(oldHppAvg))
	newVal := decimal.NewFromInt(unitsProduced).Mul(decimal.NewFromInt(unitHpp))
	return oldVal.Add(newVal).Div(decimal.NewFromInt(oldStock + unitsProduced)).Round(0).IntPart()
}
