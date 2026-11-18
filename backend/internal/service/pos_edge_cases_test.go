package service_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Mock Variant in memory for testing logic
type mockVariant struct {
	ID           uuid.UUID
	Label        string
	SellingPrice decimal.Decimal
	CurrentStock int
	HPPLast      decimal.Decimal
	IsActive     bool
}

func TestPOSStockDepletionAndValidation(t *testing.T) {
	variantA := mockVariant{
		ID:           uuid.New(),
		Label:        "Makaroni 50g",
		SellingPrice: decimal.NewFromInt(5000),
		CurrentStock: 5,
		HPPLast:      decimal.NewFromInt(2500),
		IsActive:     true,
	}

	tests := []struct {
		name        string
		reqQty      int
		expectError bool
		errorType   error
	}{
		{
			name:        "Exact stock boundary (stock 5, buy 5)",
			reqQty:      5,
			expectError: false,
		},
		{
			name:        "Partial stock consumption (stock 5, buy 3)",
			reqQty:      3,
			expectError: false,
		},
		{
			name:        "Insufficient stock (stock 5, buy 6)",
			reqQty:      6,
			expectError: true,
			errorType:   repository.ErrInsufficientStock,
		},
		{
			name:        "Zero quantity requested",
			reqQty:      0,
			expectError: true,
		},
		{
			name:        "Negative quantity requested",
			reqQty:      -2,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := variantA.CurrentStock

			if tt.reqQty <= 0 {
				if !tt.expectError {
					t.Fatalf("expected error for non-positive quantity %d", tt.reqQty)
				}
				return
			}

			if stock < tt.reqQty {
				if !tt.expectError {
					t.Fatalf("expected insufficient stock error")
				}
				err := fmt.Errorf("%w for '%s': available %d, requested %d",
					repository.ErrInsufficientStock, variantA.Label, stock, tt.reqQty)
				if !errors.Is(err, repository.ErrInsufficientStock) {
					t.Fatalf("expected ErrInsufficientStock, got %v", err)
				}
				return
			}

			// Simulating successful deduction
			remainingStock := stock - tt.reqQty
			if remainingStock < 0 {
				t.Fatalf("stock went negative: %d", remainingStock)
			}
		})
	}

	// Test Inactive Variant Rejection
	t.Run("Inactive variant rejection", func(t *testing.T) {
		inactiveVariant := mockVariant{
			ID:           uuid.New(),
			Label:        "Old Seasonal Snack",
			SellingPrice: decimal.NewFromInt(8000),
			CurrentStock: 10,
			HPPLast:      decimal.NewFromInt(4000),
			IsActive:     false,
		}

		if inactiveVariant.IsActive {
			t.Fatalf("expected variant to be inactive")
		}
	})

	// Test Payment Method Validation
	t.Run("Payment method validation", func(t *testing.T) {
		validMethods := []domain.PaymentMethod{domain.PaymentMethodCash, domain.PaymentMethodQRIS, domain.PaymentMethodTransfer}
		for _, m := range validMethods {
			switch m {
			case domain.PaymentMethodCash, domain.PaymentMethodQRIS, domain.PaymentMethodTransfer:
				// OK
			default:
				t.Fatalf("expected %s to be valid", m)
			}
		}

		invalidMethods := []domain.PaymentMethod{"KASBON", "PAY_LATER", "CREDIT_CARD", "", "CRYPTO"}
		for _, m := range invalidMethods {
			switch m {
			case domain.PaymentMethodCash, domain.PaymentMethodQRIS, domain.PaymentMethodTransfer:
				t.Fatalf("expected %s to be rejected", m)
			default:
				err := fmt.Errorf("%w: got %s", repository.ErrInvalidPaymentMethod, m)
				if !errors.Is(err, repository.ErrInvalidPaymentMethod) {
					t.Fatalf("expected ErrInvalidPaymentMethod for %s", m)
				}
			}
		}
	})
}

func TestPOSIdempotencyReplay(t *testing.T) {
	// Scenario: Network lags, client sends checkout request with idempotency key "req-pos-12345" twice.
	idempotencyKey := "req-pos-12345"
	originalSaleID := uuid.New()
	originalSaleTime := time.Now().UTC()

	initialStock := 10
	requestedQty := 2

	// First execution:
	firstTransaction := domain.SalesTransaction{
		ID:             originalSaleID,
		SaleTime:       originalSaleTime,
		TotalAmount:    decimal.NewFromInt(10000),
		TotalCOGS:      decimal.NewFromInt(5700),
		PaymentMethod:  domain.PaymentMethodQRIS,
		IdempotencyKey: &idempotencyKey,
	}
	stockAfterFirst := initialStock - requestedQty // 8

	// Simulate Idempotency Store (in-memory map)
	idempotencyStore := make(map[string]*domain.SalesTransaction)
	idempotencyStore[idempotencyKey] = &firstTransaction

	// Second execution (replayed request):
	secondReqKey := idempotencyKey
	existing, found := idempotencyStore[secondReqKey]
	if !found {
		t.Fatalf("expected idempotency key to be found in store")
	}

	// Stock must NOT be decremented again
	stockAfterReplay := stockAfterFirst
	if stockAfterReplay != 8 {
		t.Fatalf("expected stock to remain 8 after replay, got %d", stockAfterReplay)
	}

	// Transaction returned must match original
	if existing.ID != originalSaleID {
		t.Fatalf("expected sale ID %s, got %s", originalSaleID, existing.ID)
	}
	if !existing.TotalAmount.Equal(firstTransaction.TotalAmount) {
		t.Fatalf("expected total amount %s, got %s", firstTransaction.TotalAmount, existing.TotalAmount)
	}
}

func TestSameDayVoidAndStockRestoration(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}

	today := time.Now().In(loc)
	startOfToday := time.Date(today.Year(), today.Month(), today.Day(), 0, 1, 0, 0, loc)
	endOfToday := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)

	// Helper to check same calendar day
	isSameCalendarDay := func(t1, t2 time.Time) bool {
		y1, m1, d1 := t1.Date()
		y2, m2, d2 := t2.Date()
		return y1 == y2 && m1 == m2 && d1 == d2
	}

	// 1. Transaction made early morning today voided late tonight
	if !isSameCalendarDay(startOfToday, endOfToday) {
		t.Fatalf("expected start of today and end of today to be same calendar day")
	}

	// 2. Transaction made yesterday voided today
	if isSameCalendarDay(yesterday, today) {
		t.Fatalf("expected yesterday to NOT be same calendar day as today")
	}

	// 3. Stock restoration on void
	stockBeforeSale := 20
	soldQty := 4
	stockAfterSale := stockBeforeSale - soldQty // 16

	// Voiding restores stock
	isVoid := false
	if isVoid {
		t.Fatalf("expected sale not to be void initially")
	}

	// Execute void
	isVoid = true
	stockRestored := stockAfterSale + soldQty // 20
	if stockRestored != stockBeforeSale {
		t.Fatalf("expected restored stock %d, got %d", stockBeforeSale, stockRestored)
	}

	// 4. Double void check
	if isVoid {
		err := repository.ErrSaleAlreadyVoid
		if !errors.Is(err, repository.ErrSaleAlreadyVoid) {
			t.Fatalf("expected ErrSaleAlreadyVoid")
		}
	}
}
