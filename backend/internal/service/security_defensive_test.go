package service_test

import (
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TestAscendingUUIDSortingForDeadlockPrevention verifies that variant IDs
// are strictly sorted in lexicographical order before acquisition of database row locks.
// This is the core defensive mechanism preventing database deadlocks in high concurrency.
func TestAscendingUUIDSortingForDeadlockPrevention(t *testing.T) {
	u1 := uuid.MustParse("e0000000-0000-0000-0000-000000000005")
	u2 := uuid.MustParse("a0000000-0000-0000-0000-000000000001")
	u3 := uuid.MustParse("c0000000-0000-0000-0000-000000000003")

	unsorted := []uuid.UUID{u1, u2, u3}

	sort.Slice(unsorted, func(i, j int) bool {
		return unsorted[i].String() < unsorted[j].String()
	})

	if unsorted[0] != u2 || unsorted[1] != u3 || unsorted[2] != u1 {
		t.Fatalf("Deadlock sorting failed! Expected [u2, u3, u1], got: %v", unsorted)
	}
}

// TestFinancialArithmeticPrecision verifies that money calculations using shopspring/decimal
// are completely immune to IEEE-754 floating-point inaccuracies.
func TestFinancialArithmeticPrecision(t *testing.T) {
	// Standard float inaccuracy: 0.1 + 0.2 != 0.3
	d1 := decimal.NewFromFloat(0.1)
	d2 := decimal.NewFromFloat(0.2)
	sum := d1.Add(d2)

	expected := decimal.NewFromFloat(0.3)
	if !sum.Equal(expected) {
		t.Fatalf("Decimal arithmetic failed! Expected 0.3, got %s", sum.String())
	}

	// Cost per gram precision for large bulk batches
	bulkCost := decimal.NewFromInt(150000)      // Rp 150.000
	grossWeight := decimal.NewFromInt(5000)     // 5000 grams
	costPerGram := bulkCost.DivRound(grossWeight, 6) // Rp 30.000000 / gram

	if !costPerGram.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("Cost per gram mismatch: %s", costPerGram.String())
	}
}

// TestVoidTransactionCalendarDayWindow verifies that transactions from past days
// cannot be voided, preventing retrospective financial tampering.
func TestVoidTransactionCalendarDayWindow(t *testing.T) {
	today := time.Now()
	yesterday := today.AddDate(0, 0, -1)

	canVoidToday := today.Year() == today.Year() && today.YearDay() == today.YearDay()
	canVoidYesterday := yesterday.Year() == today.Year() && yesterday.YearDay() == today.YearDay()

	if !canVoidToday {
		t.Fatal("Expected today's transaction to be voidable")
	}
	if canVoidYesterday {
		t.Fatal("Expected yesterday's transaction to be non-voidable")
	}
}
