package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/testutil"
)

var errLimitReached = errors.New("promotion usage limit reached")

// Covers BR-PROMO-02: concurrent orders must not exceed a promotion's total
// use limit. postgresOrderTx.GetPromotionByCode locks the promotion row with
// FOR UPDATE so counting uses and inserting a use are serialized.
func TestConcurrentPromotionUseEnforcesLimit(t *testing.T) {
	ctx := context.Background()
	conn := testutil.Postgres(t)
	p := &Postgres{conn: conn, queries: db.New(conn)}

	code := fmt.Sprintf("ONCE-%d", time.Now().UnixNano())
	promo, err := p.CreatePromotion(ctx, db.CreatePromotionParams{
		Code: code, Name: "Single Use", Type: "fixed", Value: "1.00",
		MinSubtotal: "0.00",
		IsActive:    true, StartsAt: time.Now().Add(-time.Hour),
		TotalUses: sql.NullInt32{Int32: 1, Valid: true},
	})
	if err != nil {
		t.Fatalf("CreatePromotion: %v", err)
	}

	const attempts = 8
	orderIDs := make([]int64, attempts)
	for i := range orderIDs {
		order, err := p.queries.CreateOrder(ctx, db.CreateOrderParams{
			OrderType: "dine_in", Subtotal: "10.00", DiscountAmount: "0.00",
			PromotionDiscount: "0.00", TaxAmount: "0.00", Total: "10.00",
			Currency: "USD", TaxRate: "0.0000",
		})
		if err != nil {
			t.Fatalf("CreateOrder: %v", err)
		}
		orderIDs[i] = order.ID
	}

	var succeeded atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := p.WithinOrderTx(ctx, func(tx OrderTx) error {
				locked, err := tx.GetPromotionByCode(ctx, code)
				if err != nil {
					return err
				}
				used, err := tx.CountPromotionUses(ctx, locked.ID)
				if err != nil {
					return err
				}
				if used >= locked.TotalUses.Int32 {
					return errLimitReached
				}
				_, err = tx.CreatePromotionUse(ctx, db.CreatePromotionUseParams{
					PromotionID: locked.ID,
					OrderID:     orderIDs[i],
				})
				return err
			})
			if err == nil {
				succeeded.Add(1)
			} else if !errors.Is(err, errLimitReached) {
				t.Errorf("attempt %d: unexpected error: %v", i, err)
			}
		}(i)
	}
	wg.Wait()

	if got := succeeded.Load(); got != 1 {
		t.Fatalf("promotion applied %d times, want 1", got)
	}
	used, err := p.CountPromotionUses(ctx, promo.ID)
	if err != nil {
		t.Fatalf("CountPromotionUses: %v", err)
	}
	if used != 1 {
		t.Fatalf("promotion_uses = %d, want 1", used)
	}
}
