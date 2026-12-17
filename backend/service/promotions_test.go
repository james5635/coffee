package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakePromotionLookup is an in-memory promotionLookup.
type fakePromotionLookup struct {
	promotion   db.Promotion
	totalUses   int32
	perCustomer int32
}

func (f *fakePromotionLookup) GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error) {
	if f.promotion.Code != code {
		return db.Promotion{}, repository.ErrNotFound
	}
	return f.promotion, nil
}

func (f *fakePromotionLookup) CountPromotionUses(ctx context.Context, promotionID int64) (int32, error) {
	return f.totalUses, nil
}

func (f *fakePromotionLookup) CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error) {
	return f.perCustomer, nil
}

func activePromotion(pType, value string) db.Promotion {
	return db.Promotion{
		ID: 1, Code: "PROMO", Type: pType, Value: value, IsActive: true,
		StartsAt: time.Now().Add(-time.Hour),
	}
}

func TestPricePromotionPercentage(t *testing.T) {
	lookup := &fakePromotionLookup{promotion: activePromotion("percentage", "10.00")}
	_, discount, err := pricePromotion(context.Background(), lookup, "PROMO", 2000, nil)
	if err != nil {
		t.Fatalf("pricePromotion: %v", err)
	}
	if discount != 200 {
		t.Errorf("discount = %d, want 200", discount)
	}
}

func TestPricePromotionFixedIsCappedAtSubtotal(t *testing.T) {
	lookup := &fakePromotionLookup{promotion: activePromotion("fixed", "50.00")}
	_, discount, err := pricePromotion(context.Background(), lookup, "PROMO", 1000, nil)
	if err != nil {
		t.Fatalf("pricePromotion: %v", err)
	}
	if discount != 1000 {
		t.Errorf("discount = %d, want 1000 (capped at subtotal)", discount)
	}
}

func TestPricePromotionMaxDiscountCaps(t *testing.T) {
	promotion := activePromotion("percentage", "50.00")
	promotion.MaxDiscount = sqlNullString("3.00")
	lookup := &fakePromotionLookup{promotion: promotion}
	_, discount, err := pricePromotion(context.Background(), lookup, "PROMO", 2000, nil)
	if err != nil {
		t.Fatalf("pricePromotion: %v", err)
	}
	if discount != 300 {
		t.Errorf("discount = %d, want 300", discount)
	}
}

func TestPricePromotionRejections(t *testing.T) {
	cases := []struct {
		name      string
		promotion db.Promotion
		subtotal  Money
	}{
		{"inactive", func() db.Promotion {
			p := activePromotion("percentage", "10.00")
			p.IsActive = false
			return p
		}(), 2000},
		{"not started", func() db.Promotion {
			p := activePromotion("percentage", "10.00")
			p.StartsAt = time.Now().Add(time.Hour)
			return p
		}(), 2000},
		{"expired", func() db.Promotion {
			p := activePromotion("percentage", "10.00")
			p.EndsAt = sqlNullTime(time.Now().Add(-time.Minute))
			return p
		}(), 2000},
		{"below minimum", func() db.Promotion {
			p := activePromotion("percentage", "10.00")
			p.MinSubtotal = "50.00"
			return p
		}(), 2000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lookup := &fakePromotionLookup{promotion: tc.promotion}
			if _, _, err := pricePromotion(context.Background(), lookup, "PROMO", tc.subtotal, nil); !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestPricePromotionUsageLimits(t *testing.T) {
	promotion := activePromotion("percentage", "10.00")
	promotion.TotalUses = sqlNullInt32(2)
	promotion.UsesPerCustomer = sqlNullInt32(1)

	exhausted := &fakePromotionLookup{promotion: promotion, totalUses: 2}
	if _, _, err := pricePromotion(context.Background(), exhausted, "PROMO", 2000, nil); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("total uses: expected ErrInvalidInput, got %v", err)
	}

	customerExhausted := &fakePromotionLookup{promotion: promotion, totalUses: 1, perCustomer: 1}
	customerID := int64(7)
	if _, _, err := pricePromotion(context.Background(), customerExhausted, "PROMO", 2000, &customerID); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("per customer: expected ErrInvalidInput, got %v", err)
	}

	available := &fakePromotionLookup{promotion: promotion, totalUses: 1, perCustomer: 0}
	if _, _, err := pricePromotion(context.Background(), available, "PROMO", 2000, &customerID); err != nil {
		t.Errorf("available: unexpected error %v", err)
	}
}

func TestValidatePromotionValues(t *testing.T) {
	if err := validatePromotionValues("percentage", "101.00", "0", sqlNullString("")); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("percentage over 100: expected ErrInvalidInput, got %v", err)
	}
	if err := validatePromotionValues("percentage", "0", "0", sqlNullString("")); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("zero value: expected ErrInvalidInput, got %v", err)
	}
	if err := validatePromotionValues("fixed", "5.00", "0", sqlNullString("")); err != nil {
		t.Errorf("valid fixed: unexpected error %v", err)
	}
}

func sqlNullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func sqlNullInt32(value int32) sql.NullInt32 {
	return sql.NullInt32{Int32: value, Valid: value != 0}
}

// Covers BR-PROMO-03: at most one promotion applies to an order.
func TestAnOrderAcceptsAtMostOnePromotion(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	repo.promotions["TEN"] = db.Promotion{ID: 1, Code: "TEN", Type: "percentage", Value: "10.00", IsActive: true, StartsAt: time.Now().Add(-time.Hour)}
	repo.promotionUseExists = true
	svc := NewOrderService(repo, nil)
	if _, err := svc.ApplyPromotion(staffPrincipal(), 1, "TEN"); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("second promotion: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-PROMO-06: only an admin creates, edits or deactivates promotions.
func TestOnlyAdminsManagePromotions(t *testing.T) {
	svc := NewPromotionService(&fakePromotionRepository{})
	cashier := ctxWithPrincipal(principal(1, []string{"cashier"}, []string{"promotion.apply"}))
	if _, err := svc.CreatePromotion(cashier, CreatePromotionInput{
		Code: "X", Name: "X", Type: "percentage", Value: "10.00", StartsAt: time.Now(),
	}); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier creating promotion: expected ErrForbidden, got %v", err)
	}
}

// fakePromotionRepository satisfies the interface through embedding; only the
// methods used by a test are implemented.
type fakePromotionRepository struct{ repository.PromotionRepository }
