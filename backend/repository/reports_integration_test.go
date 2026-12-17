package repository

import (
	"database/sql"

	"context"
	"fmt"
	"testing"
	"time"

	db "github.com/james5635/coffee/backend/db"
)

// reportsIntegrationDB opens the live database for report integration tests.
// It is skipped when no database is available.
func reportsIntegrationDB(t *testing.T) *Postgres {
	t.Helper()
	ctx := context.Background()
	dsn := "postgres://coffee:coffee@localhost:5432/coffee?sslmode=disable"
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Skipf("skipping integration test: cannot open db: %v", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		t.Skipf("skipping integration test: cannot ping db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return &Postgres{conn: conn, queries: db.New(conn)}
}

// seedOrderWithPayment creates an order in the given status with one succeeded
// payment of the given amount, created inside the reporting window. It returns
// the order ID and registers cleanup.
func seedOrderWithPayment(t *testing.T, p *Postgres, status string, amountCents int, createdAt time.Time) int64 {
	t.Helper()
	ctx := context.Background()
	amount := fmt.Sprintf("%d.%02d", amountCents/100, amountCents%100)
	var orderID int64
	if err := p.conn.QueryRowContext(ctx,
		`INSERT INTO orders (status, order_type, subtotal, tax_amount, total, currency, created_at)
		 VALUES ($1, 'takeaway', $2, 0, $2, 'USD', $3) RETURNING id`,
		status, amount, createdAt).Scan(&orderID); err != nil {
		t.Fatalf("insert order: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM payments WHERE order_id = $1", orderID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM orders WHERE id = $1", orderID)
	})
	if _, err := p.conn.ExecContext(ctx,
		`INSERT INTO payments (order_id, kind, status, method, amount, created_at)
		 VALUES ($1, 'payment', 'succeeded', 'cash', $2, $3)`,
		orderID, amount, createdAt); err != nil {
		t.Fatalf("insert payment: %v", err)
	}
	return orderID
}

// TestPeriodTotalsExcludesCancelledOrders is the regression test for the
// reporting bug where a cancelled order's payment was counted as gross sales
// while the cancelled order itself was excluded from the order count. Money
// aggregates and order counts must agree: a cancelled order contributes
// neither revenue nor an order.
func TestPeriodTotalsExcludesCancelledOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now().Add(24 * time.Hour)

	before, err := p.PeriodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodTotals (before): %v", err)
	}
	beforeCount, err := p.PeriodOrderCount(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodOrderCount (before): %v", err)
	}

	seedOrderWithPayment(t, p, "cancelled", 1234, time.Now())

	after, err := p.PeriodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodTotals (after): %v", err)
	}
	afterCount, err := p.PeriodOrderCount(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodOrderCount (after): %v", err)
	}

	if after.Gross != before.Gross {
		t.Errorf("gross sales must not include a cancelled order's payment: before=%s after=%s",
			before.Gross, after.Gross)
	}
	if afterCount != beforeCount {
		t.Errorf("order count must not include a cancelled order: before=%d after=%d",
			beforeCount, afterCount)
	}
}

// TestPeriodTotalsIncludesCompletedOrders guards the fix above: a completed
// order's payment must still be counted as gross sales.
func TestPeriodTotalsIncludesCompletedOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now().Add(24 * time.Hour)

	before, err := p.PeriodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodTotals (before): %v", err)
	}
	beforeCount, err := p.PeriodOrderCount(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodOrderCount (before): %v", err)
	}

	seedOrderWithPayment(t, p, "completed", 1234, time.Now())

	after, err := p.PeriodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodTotals (after): %v", err)
	}
	afterCount, err := p.PeriodOrderCount(ctx, start, end)
	if err != nil {
		t.Fatalf("PeriodOrderCount (after): %v", err)
	}

	if after.Gross == before.Gross {
		t.Errorf("gross sales must include a completed order's payment: before=%s after=%s",
			before.Gross, after.Gross)
	}
	if afterCount != beforeCount+1 {
		t.Errorf("order count must include a completed order: before=%d after=%d",
			beforeCount, afterCount)
	}
}

// TestSalesTrendExcludesCancelledOrders is the regression test for the same
// bug in the seven-day trend: a cancelled order must contribute neither net
// sales nor an order to its day.
func TestSalesTrendExcludesCancelledOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	tz := "UTC"
	before, err := p.SalesTrend(ctx, tz, 7)
	if err != nil {
		t.Fatalf("SalesTrend (before): %v", err)
	}

	seedOrderWithPayment(t, p, "cancelled", 4321, time.Now())

	after, err := p.SalesTrend(ctx, tz, 7)
	if err != nil {
		t.Fatalf("SalesTrend (after): %v", err)
	}

	beforeByDay := indexDayPoints(before)
	afterByDay := indexDayPoints(after)
	today := time.Now().UTC().Format("2006-01-02")
	if afterByDay[today].NetSales != beforeByDay[today].NetSales {
		t.Errorf("trend net sales must not include a cancelled order: before=%s after=%s",
			beforeByDay[today].NetSales, afterByDay[today].NetSales)
	}
	if afterByDay[today].OrderCount != beforeByDay[today].OrderCount {
		t.Errorf("trend order count must not include a cancelled order: before=%d after=%d",
			beforeByDay[today].OrderCount, afterByDay[today].OrderCount)
	}
}

// TestPaymentMethodTotalsExcludesCancelledOrders keeps the payment-method
// split consistent with gross sales: cancelled orders must not appear in it.
func TestPaymentMethodTotalsExcludesCancelledOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now().Add(24 * time.Hour)

	before, err := p.PaymentMethodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PaymentMethodTotals (before): %v", err)
	}

	seedOrderWithPayment(t, p, "cancelled", 2468, time.Now())

	after, err := p.PaymentMethodTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("PaymentMethodTotals (after): %v", err)
	}

	if totalSplitAmount(after) != totalSplitAmount(before) {
		t.Errorf("payment method split must not include a cancelled order: before=%d after=%d",
			totalSplitAmount(before), totalSplitAmount(after))
	}
}

// TestRefundTotalsExcludesCancelledOrders keeps the refund summary consistent
// with net sales: a refund against a cancelled order is not a refund.
func TestRefundTotalsExcludesCancelledOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now().Add(24 * time.Hour)

	before, err := p.RefundTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("RefundTotals (before): %v", err)
	}

	orderID := seedOrderWithPayment(t, p, "cancelled", 1000, time.Now())
	if _, err := p.conn.ExecContext(ctx,
		`INSERT INTO payments (order_id, kind, status, method, amount, created_at)
		 VALUES ($1, 'refund', 'succeeded', 'cash', 5.00, now())`, orderID); err != nil {
		t.Fatalf("insert refund: %v", err)
	}

	after, err := p.RefundTotals(ctx, start, end)
	if err != nil {
		t.Fatalf("RefundTotals (after): %v", err)
	}

	if after.Count != before.Count || after.Total != before.Total {
		t.Errorf("refund totals must not include a cancelled order's refund: before=%+v after=%+v",
			before, after)
	}
}

// TestRecentRefundsExcludesCancelledOrders keeps the recent-refund list
// consistent with the refund totals.
func TestRecentRefundsExcludesCancelledOrders(t *testing.T) {
	ctx := context.Background()
	p := reportsIntegrationDB(t)

	before, err := p.RecentRefunds(ctx, 100)
	if err != nil {
		t.Fatalf("RecentRefunds (before): %v", err)
	}

	orderID := seedOrderWithPayment(t, p, "cancelled", 1000, time.Now())
	if _, err := p.conn.ExecContext(ctx,
		`INSERT INTO payments (order_id, kind, status, method, amount, created_at)
		 VALUES ($1, 'refund', 'succeeded', 'cash', 7.00, now())`, orderID); err != nil {
		t.Fatalf("insert refund: %v", err)
	}

	after, err := p.RecentRefunds(ctx, 100)
	if err != nil {
		t.Fatalf("RecentRefunds (after): %v", err)
	}

	if len(after) != len(before) {
		t.Errorf("recent refunds must not include a cancelled order's refund: before=%d after=%d",
			len(before), len(after))
	}
}

func indexDayPoints(points []db.SalesTrendRow) map[string]db.SalesTrendRow {
	indexed := make(map[string]db.SalesTrendRow, len(points))
	for _, point := range points {
		indexed[point.Day] = point
	}
	return indexed
}

// totalSplitAmount sums decimal amounts in cents without floats.
func totalSplitAmount(points []db.PaymentMethodTotalsRow) int64 {
	var total int64
	for _, point := range points {
		for _, c := range point.Amount {
			if c == '.' || c == '-' {
				continue
			}
			total = total*10 + int64(c-'0')
		}
	}
	return total
}
