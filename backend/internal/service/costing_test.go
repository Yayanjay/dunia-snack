package service

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalcBulkPurchaseMultiPack(t *testing.T) {
	// Scenario: Supplier sells 1 kg bags, owner buys 3 x 1kg @ Rp 35.000 + ongkir Rp 15.000
	gross, total, cpg, err := CalcBulkPurchase(1000, 3, 35000, 15000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gross != 3000 {
		t.Fatalf("expected grossWeight=3000, got %d", gross)
	}
	if total != 120000 {
		t.Fatalf("expected totalCost=120000, got %d", total)
	}
	if !cpg.Equal(decimal.NewFromInt(40)) {
		t.Fatalf("expected costPerGram=40.000000, got %s", cpg.StringFixed(6))
	}
}

func TestCalcPackagingWeightedAvg(t *testing.T) {
	// Old stock 50 @ 300.00 + 100 @ total 45000 (unit 450) => 60000 / 150 = 400.00
	newStock, unitCost, newAvg, err := CalcPackagingWeightedAvg(50, decimal.NewFromInt(300), 100, 45000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newStock != 150 {
		t.Fatalf("expected newStock=150, got %d", newStock)
	}
	if !unitCost.Equal(decimal.NewFromInt(450)) {
		t.Fatalf("expected unitCost=450, got %s", unitCost.String())
	}
	if !newAvg.Equal(decimal.NewFromInt(400)) {
		t.Fatalf("expected newAvg=400, got %s", newAvg.String())
	}
}

func TestCalcRepackingBatchAndAntiDoubleCountingWaste(t *testing.T) {
	// Weight used = 1000g, waste = 40g, tasting = 10g @ Rp 40/g.
	// Tasting cost = 10 * 40 = 400.
	// Allocatable snack cost = (1000 - 10) * 40 = 39.600 (waste 40g is absorbed in HPP!).
	// Outputs: 12x Small 50g (600g, pkg=500) + 3x Regular 100g (300g, pkg=700).
	// Total target weight = 900g.
	// Small share = 600/900 = 2/3 -> 26.400 / 12 = 2.200 + 500 = Rp 2.700.
	// Regular share = 300/900 = 1/3 -> 13.200 / 3 = 4.400 + 700 = Rp 5.100.
	cpg := decimal.NewFromInt(40)
	res, err := CalcRepackingBatch(1000, 40, 10, cpg, []RepackOutputCalcInput{
		{VariantID: "v-small", TargetWeightGrams: 50, UnitsProduced: 12, PkgCostPerUnit: decimal.NewFromInt(500)},
		{VariantID: "v-reg", TargetWeightGrams: 100, UnitsProduced: 3, PkgCostPerUnit: decimal.NewFromInt(700)},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TastingCost != 400 {
		t.Fatalf("expected TastingCost=400, got %d", res.TastingCost)
	}
	if res.TotalPackagingCost != (12*500 + 3*700) {
		t.Fatalf("expected TotalPackagingCost=8100, got %d", res.TotalPackagingCost)
	}
	if res.TotalBatchCost != (39600 + 8100) {
		t.Fatalf("expected TotalBatchCost=47700, got %d", res.TotalBatchCost)
	}
	if res.Outputs[0].UnitHPP != 2700 {
		t.Fatalf("expected Small UnitHPP=2700, got %d", res.Outputs[0].UnitHPP)
	}
	if res.Outputs[1].UnitHPP != 5100 {
		t.Fatalf("expected Regular UnitHPP=5100, got %d", res.Outputs[1].UnitHPP)
	}
}

func TestCalcWeightedAvgHPP(t *testing.T) {
	if got := CalcWeightedAvgHPP(0, 0, 10, 2700); got != 2700 {
		t.Fatalf("expected old_stock=0 HPP=2700, got %d", got)
	}
	// 10 packs @ 2400 + 10 packs @ 3000 = 2700 avg
	if got := CalcWeightedAvgHPP(10, 2400, 10, 3000); got != 2700 {
		t.Fatalf("expected weighted avg HPP=2700, got %d", got)
	}
}
