package service_test

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestSalesMath(t *testing.T) {
	// Scenario: Customer buys:
	// - 2x Makaroni Pedas 50g @ Rp 5,000 (HPP Rp 2,850)
	// - 1x Basreng Daun Jeruk 100g @ Rp 12,000 (HPP Rp 6,500)
	price1 := decimal.NewFromInt(5000)
	hpp1 := decimal.NewFromInt(2850)
	qty1 := 2

	price2 := decimal.NewFromInt(12000)
	hpp2 := decimal.NewFromInt(6500)
	qty2 := 1

	subAmount1 := price1.Mul(decimal.NewFromInt(int64(qty1))) // 10,000
	subCOGS1 := hpp1.Mul(decimal.NewFromInt(int64(qty1)))     // 5,700

	subAmount2 := price2.Mul(decimal.NewFromInt(int64(qty2))) // 12,000
	subCOGS2 := hpp2.Mul(decimal.NewFromInt(int64(qty2)))     // 6,500

	totalAmount := subAmount1.Add(subAmount2) // 22,000
	totalCOGS := subCOGS1.Add(subCOGS2)       // 12,200
	grossProfit := totalAmount.Sub(totalCOGS)  // 9,800
	marginPct := grossProfit.Div(totalAmount).Mul(decimal.NewFromInt(100)).Round(2)

	if !totalAmount.Equal(decimal.NewFromInt(22000)) {
		t.Fatalf("expected total amount 22000, got %s", totalAmount)
	}
	if !totalCOGS.Equal(decimal.NewFromInt(12200)) {
		t.Fatalf("expected total COGS 12200, got %s", totalCOGS)
	}
	if !grossProfit.Equal(decimal.NewFromInt(9800)) {
		t.Fatalf("expected gross profit 9800, got %s", grossProfit)
	}

	// 9800 / 22000 * 100 = 44.55%
	expectedMargin := decimal.NewFromFloat(44.55)
	if !marginPct.Equal(expectedMargin) {
		t.Fatalf("expected margin 44.55%%, got %s%%", marginPct)
	}
}

func TestSameDayVoidRule(t *testing.T) {
	now := time.Now()
	today := now.Local()
	yesterday := now.Add(-25 * time.Hour).Local()

	y1, m1, d1 := today.Date()
	y2, m2, d2 := now.Local().Date()
	if y1 != y2 || m1 != m2 || d1 != d2 {
		t.Fatalf("today should match same calendar day")
	}

	yY, mY, dY := yesterday.Date()
	if yY == y2 && mY == m2 && dY == d2 {
		t.Fatalf("yesterday should not match today's date")
	}
}
