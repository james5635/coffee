package service

import (
	"database/sql"
	"errors"
	"testing"
)

// Covers BR-PRICE-01: line total = (unit price + modifier deltas) × quantity.
func TestLineTotalMultipliesUnitPriceAndQuantity(t *testing.T) {
	unit, err := addMoney(250, 25)
	if err != nil {
		t.Fatalf("addMoney: %v", err)
	}
	total, err := multiplyMoney(unit, 3)
	if err != nil {
		t.Fatalf("multiplyMoney: %v", err)
	}
	if total != 825 {
		t.Errorf("line total = %d, want 825", total)
	}
}

// Covers BR-PRICE-02: tax is round-half-up of the discounted subtotal.
func TestTaxRoundsHalfUp(t *testing.T) {
	cases := []struct {
		subtotal Money
		rate     TaxRate
		want     Money
	}{
		{100, 5000, 5},     // 5.00 exactly
		{110, 5000, 6},     // 5.50 rounds half-up
		{105, 5000, 5},     // 5.25 rounds down
		{0, 5000, 0},       // no tax on zero
		{100, 0, 0},        // zero rate
		{100, 100000, 100}, // 100%
	}
	for _, tc := range cases {
		got, err := calculateTax(tc.subtotal, tc.rate)
		if err != nil {
			t.Fatalf("calculateTax(%d,%d): %v", tc.subtotal, tc.rate, err)
		}
		if got != tc.want {
			t.Errorf("calculateTax(%d,%d) = %d, want %d", tc.subtotal, tc.rate, got, tc.want)
		}
	}
}

// Covers BR-PRICE-04: a manual discount is an admin operation.
func TestManualDiscountIsAdminOnly(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	svc := NewOrderService(repo, nil)

	cashier := staffPrincipal()
	if _, err := svc.ApplyManualDiscount(cashier, 1, "1.00", "loyalty"); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier manual discount: expected ErrForbidden, got %v", err)
	}
	admin := adminPrincipal()
	if _, err := svc.ApplyManualDiscount(admin, 1, "1.00", "loyalty"); err != nil {
		t.Errorf("admin manual discount: %v", err)
	}
	if _, err := svc.ApplyManualDiscount(admin, 1, "1.00", ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("missing reason: expected ErrInvalidInput, got %v", err)
	}
}
