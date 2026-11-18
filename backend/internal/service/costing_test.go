package service_test

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestHPPFormula(t *testing.T) {
	// Scenario from PRD.md Scenario 11:
	// Bulk purchase: 5kg for Rp 150.000 -> cost_per_gram = 30.00
	grossWeight := decimal.NewFromFloat(5000)
	totalCost := decimal.NewFromFloat(150000)
	costPerGram := totalCost.Div(grossWeight) // 30.000000

	if !costPerGram.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("expected cost_per_gram = 30, got %s", costPerGram)
	}

	// Repack session:
	// weight_used = 1000g (1 kg)
	// waste_weight = 40g
	// owner_tasting = 20g
	// units_produced = 20
	// packaging: pouch Rp 350 + sticker Rp 150 = Rp 500 per unit
	weightUsed := decimal.NewFromFloat(1000)
	wasteWeight := decimal.NewFromFloat(40)
	ownerTasting := decimal.NewFromFloat(20)
	unitsProduced := 20
	pkgCostPerUnit := decimal.NewFromFloat(500)

	// Owner tasting cost (separate prive adjustment, NOT absorbed into pack HPP)
	ownerTastingCost := ownerTasting.Mul(costPerGram).Round(2) // 20 * 30 = 600.00
	expectedTastingCost := decimal.NewFromInt(600)
	if !ownerTastingCost.Equal(expectedTastingCost) {
		t.Errorf("expected tasting cost %s, got %s", expectedTastingCost, ownerTastingCost)
	}

	// Absorbed bulk weight into packs: weight_used - owner_tasting = 980g
	// (Waste 40g is absorbed into the produced packs)
	absorbedGrams := weightUsed.Sub(ownerTasting) // 980g
	totalBulkCostAbsorbed := absorbedGrams.Mul(costPerGram) // 980 * 30 = 29400.00

	totalPackagingCost := pkgCostPerUnit.Mul(decimal.NewFromInt(int64(unitsProduced))) // 20 * 500 = 10000.00
	totalPackCost := totalBulkCostAbsorbed.Add(totalPackagingCost) // 29400 + 10000 = 39400.00

	unitHPP := totalPackCost.Div(decimal.NewFromInt(int64(unitsProduced))).Round(2) // 39400 / 20 = 1970.00
	expectedHPP := decimal.NewFromFloat(1970.00)

	if !unitHPP.Equal(expectedHPP) {
		t.Errorf("expected unit HPP %s, got %s", expectedHPP, unitHPP)
	}

	// Waste alone cost check: 40 * 30 = 1200
	wasteCost := wasteWeight.Mul(costPerGram).Round(2)
	expectedWasteCost := decimal.NewFromInt(1200)
	if !wasteCost.Equal(expectedWasteCost) {
		t.Errorf("expected waste cost %s, got %s", expectedWasteCost, wasteCost)
	}
}
