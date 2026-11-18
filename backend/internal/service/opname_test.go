package service_test

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestOpnameDiscrepancyMath(t *testing.T) {
	// Scenario: Desk physical audit
	// Variant 1: Makaroni 50g: System stock 15, physical 12 -> diff -3 (Shrinkage loss)
	// Variant 2: Keripik Kaca 100g: System stock 5, physical 6 -> diff +1 (Surplus)
	hpp1 := decimal.NewFromInt(2850)
	sys1 := 15
	phys1 := 12
	diff1 := phys1 - sys1 // -3

	hpp2 := decimal.NewFromInt(6500)
	sys2 := 5
	phys2 := 6
	diff2 := phys2 - sys2 // +1

	shrinkageCost := decimal.Zero
	surplusCost := decimal.Zero

	if diff1 < 0 {
		missing := decimal.NewFromInt(int64(-diff1))
		shrinkageCost = shrinkageCost.Add(missing.Mul(hpp1))
	}
	if diff2 > 0 {
		surplus := decimal.NewFromInt(int64(diff2))
		surplusCost = surplusCost.Add(surplus.Mul(hpp2))
	}

	// Shrinkage: 3 * 2850 = 8550
	expectedShrinkage := decimal.NewFromInt(8550)
	if !shrinkageCost.Equal(expectedShrinkage) {
		t.Fatalf("expected shrinkage cost 8550, got %s", shrinkageCost)
	}

	// Surplus: 1 * 6500 = 6500
	expectedSurplus := decimal.NewFromInt(6500)
	if !surplusCost.Equal(expectedSurplus) {
		t.Fatalf("expected surplus cost 6500, got %s", surplusCost)
	}
}
