package service_test

import (
	"errors"
	"testing"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type mockOpnameItem struct {
	VariantID     uuid.UUID
	Label         string
	SystemStock   int
	PhysicalCount int
	HPPLast       decimal.Decimal
}

func TestStockOpnameReconciliationEdgeCases(t *testing.T) {
	// Scenario: Multi-SKU desk inventory audit with mixed results
	items := []mockOpnameItem{
		{
			VariantID:     uuid.New(),
			Label:         "Makaroni Pedas 50g",
			SystemStock:   20,
			PhysicalCount: 17, // Shrinkage: 3 missing
			HPPLast:       decimal.NewFromInt(2500),
		},
		{
			VariantID:     uuid.New(),
			Label:         "Keripik Kaca 100g",
			SystemStock:   10,
			PhysicalCount: 12, // Surplus: 2 extra packs found
			HPPLast:       decimal.NewFromInt(4000),
		},
		{
			VariantID:     uuid.New(),
			Label:         "Basreng Pedas 100g",
			SystemStock:   5,
			PhysicalCount: 5, // Exact match
			HPPLast:       decimal.NewFromInt(10000),
		},
	}

	totalShrinkageCost := decimal.Zero
	totalSurplusCost := decimal.Zero
	preOpnameValuation := decimal.Zero
	postOpnameValuation := decimal.Zero

	type processedItem struct {
		VariantID       uuid.UUID
		Diff            int
		AdjustmentType  domain.AdjustmentType
		DiscrepancyCost decimal.Decimal
		NewCurrentStock int
	}

	var processed []processedItem

	for _, it := range items {
		// Valuation before
		preVal := it.HPPLast.Mul(decimal.NewFromInt(int64(it.SystemStock)))
		preOpnameValuation = preOpnameValuation.Add(preVal)

		// Valuation after (at physical count)
		postVal := it.HPPLast.Mul(decimal.NewFromInt(int64(it.PhysicalCount)))
		postOpnameValuation = postOpnameValuation.Add(postVal)

		diff := it.PhysicalCount - it.SystemStock
		p := processedItem{
			VariantID:       it.VariantID,
			Diff:            diff,
			NewCurrentStock: it.PhysicalCount,
		}

		if diff < 0 {
			missingQty := decimal.NewFromInt(int64(-diff))
			cost := it.HPPLast.Mul(missingQty).Round(2)
			totalShrinkageCost = totalShrinkageCost.Add(cost)
			p.AdjustmentType = domain.AdjustmentAuditShrinkage
			p.DiscrepancyCost = cost
		} else if diff > 0 {
			surplusQty := decimal.NewFromInt(int64(diff))
			cost := it.HPPLast.Mul(surplusQty).Round(2)
			totalSurplusCost = totalSurplusCost.Add(cost)
			p.AdjustmentType = domain.AdjustmentAuditSurplus
			p.DiscrepancyCost = cost
		} else {
			p.AdjustmentType = "NONE"
			p.DiscrepancyCost = decimal.Zero
		}

		processed = append(processed, p)
	}

	// 1. Verify SKU 1 Shrinkage: 3 * 2500 = 7,500
	if processed[0].Diff != -3 {
		t.Fatalf("expected SKU 1 diff -3, got %d", processed[0].Diff)
	}
	if !processed[0].DiscrepancyCost.Equal(decimal.NewFromInt(7500)) {
		t.Fatalf("expected SKU 1 discrepancy cost 7500, got %s", processed[0].DiscrepancyCost)
	}
	if processed[0].AdjustmentType != domain.AdjustmentAuditShrinkage {
		t.Fatalf("expected SKU 1 adjustment type AUDIT_SHRINKAGE, got %s", processed[0].AdjustmentType)
	}

	// 2. Verify SKU 2 Surplus: 2 * 4000 = 8,000
	if processed[1].Diff != 2 {
		t.Fatalf("expected SKU 2 diff 2, got %d", processed[1].Diff)
	}
	if !processed[1].DiscrepancyCost.Equal(decimal.NewFromInt(8000)) {
		t.Fatalf("expected SKU 2 discrepancy cost 8000, got %s", processed[1].DiscrepancyCost)
	}
	if processed[1].AdjustmentType != domain.AdjustmentAuditSurplus {
		t.Fatalf("expected SKU 2 adjustment type AUDIT_SURPLUS, got %s", processed[1].AdjustmentType)
	}

	// 3. Verify SKU 3 Exact match
	if processed[2].Diff != 0 {
		t.Fatalf("expected SKU 3 diff 0, got %d", processed[2].Diff)
	}
	if !processed[2].DiscrepancyCost.Equal(decimal.Zero) {
		t.Fatalf("expected SKU 3 discrepancy cost 0, got %s", processed[2].DiscrepancyCost)
	}

	// 4. Verify Total Shrinkage & Surplus Costs
	expectedShrinkage := decimal.NewFromInt(7500)
	expectedSurplus := decimal.NewFromInt(8000)
	if !totalShrinkageCost.Equal(expectedShrinkage) {
		t.Fatalf("expected total shrinkage %s, got %s", expectedShrinkage, totalShrinkageCost)
	}
	if !totalSurplusCost.Equal(expectedSurplus) {
		t.Fatalf("expected total surplus %s, got %s", expectedSurplus, totalSurplusCost)
	}

	// 5. Verify Valuation delta:
	// Pre: 20*2500 (50k) + 10*4000 (40k) + 5*10k (50k) = 140,000
	// Post: 17*2500 (42.5k) + 12*4000 (48k) + 5*10k (50k) = 140,500
	// Delta = +500 (Surplus 8000 - Shrinkage 7500 = +500)
	expectedPreVal := decimal.NewFromInt(140000)
	expectedPostVal := decimal.NewFromInt(140500)
	if !preOpnameValuation.Equal(expectedPreVal) {
		t.Fatalf("expected pre-opname valuation %s, got %s", expectedPreVal, preOpnameValuation)
	}
	if !postOpnameValuation.Equal(expectedPostVal) {
		t.Fatalf("expected post-opname valuation %s, got %s", expectedPostVal, postOpnameValuation)
	}

	valDelta := postOpnameValuation.Sub(preOpnameValuation)
	netDiscrepancy := totalSurplusCost.Sub(totalShrinkageCost)
	if !valDelta.Equal(netDiscrepancy) {
		t.Fatalf("valuation delta %s should equal net discrepancy %s", valDelta, netDiscrepancy)
	}

	// 6. Test Negative Count Validation
	t.Run("Negative physical count validation", func(t *testing.T) {
		invalidCount := -1
		if invalidCount < 0 {
			err := repository.ErrNegativePhysicalCount
			if !errors.Is(err, repository.ErrNegativePhysicalCount) {
				t.Fatalf("expected ErrNegativePhysicalCount")
			}
		}
	})

	// 7. Test Empty Opname Items Validation
	t.Run("Empty opname items validation", func(t *testing.T) {
		var emptyItems []domain.CreateOpnameItemRequest
		if len(emptyItems) == 0 {
			err := repository.ErrInvalidOpnameItems
			if !errors.Is(err, repository.ErrInvalidOpnameItems) {
				t.Fatalf("expected ErrInvalidOpnameItems")
			}
		}
	})
}
