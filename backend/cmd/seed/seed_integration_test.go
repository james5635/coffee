package main

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// testDB opens the local database, skipping the test when it is unavailable.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = defaultDatabaseURL
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Skipf("skipping integration test: cannot open db: %v", err)
	}
	if err := conn.PingContext(context.Background()); err != nil {
		conn.Close()
		t.Skipf("skipping integration test: cannot ping db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func count(t *testing.T, conn *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

func TestSeedIsIdempotent(t *testing.T) {
	ctx := context.Background()
	conn := testDB(t)

	if err := Seed(ctx, conn, nil); err != nil {
		t.Fatalf("first Seed: %v", err)
	}
	orders := count(t, conn, `SELECT count(*) FROM orders WHERE notes = 'report-demo'`)
	payments := count(t, conn, `SELECT count(*) FROM payments WHERE external_reference LIKE 'report-demo%'`)
	if orders != demoDays*3 {
		t.Fatalf("demo orders = %d, want %d", orders, demoDays*3)
	}
	if payments != 133 {
		t.Fatalf("demo payments = %d, want 133 (130 payments + 3 refunds)", payments)
	}

	if err := Seed(ctx, conn, nil); err != nil {
		t.Fatalf("second Seed: %v", err)
	}
	if got := count(t, conn, `SELECT count(*) FROM orders WHERE notes = 'report-demo'`); got != orders {
		t.Errorf("demo orders after reseed = %d, want %d", got, orders)
	}
	if got := count(t, conn, `SELECT count(*) FROM payments WHERE external_reference LIKE 'report-demo%'`); got != payments {
		t.Errorf("demo payments after reseed = %d, want %d", got, payments)
	}
	if got := count(t, conn, `SELECT count(*) FROM products WHERE sku IN ('DRINK-ESP', 'DRINK-CAP', 'DRINK-TEA', 'FOOD-CRO')`); got != 4 {
		t.Errorf("seeded products = %d, want 4", got)
	}
	if got := count(t, conn, `SELECT count(*) FROM users WHERE email IN ('owner@coffee.local', 'manager@coffee.local', 'cashier@coffee.local', 'barista@coffee.local', 'customer@coffee.local')`); got != 5 {
		t.Errorf("seeded users = %d, want 5", got)
	}
}
