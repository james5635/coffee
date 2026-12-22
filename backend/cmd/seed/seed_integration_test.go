package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/testutil"
)

// testDB returns a migrated PostgreSQL container, skipped when Docker is
// unavailable.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	return testutil.Postgres(t)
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
	if orders != 45*3 {
		t.Fatalf("demo orders = %d, want %d", orders, 45*3)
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
	if got := count(t, conn, `SELECT count(*) FROM users WHERE email IN ('admin@coffee.local', 'cashier@coffee.local', 'barista@coffee.local', 'customer@coffee.local')`); got != 4 {
		t.Errorf("seeded users = %d, want 4", got)
	}
}

// Covers BR-ACC-04: the public catalog only lists available products, so the
// seeded demo products must be available for the menu to show anything.
func TestSeededProductsAppearInPublicCatalog(t *testing.T) {
	ctx := context.Background()
	conn := testDB(t)

	if err := Seed(ctx, conn, nil); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	store, err := repository.NewPostgres(conn)
	if err != nil {
		t.Fatalf("new repository: %v", err)
	}
	products, err := service.NewMenuService(store).Products(ctx, nil, false, 0, 0)
	if err != nil {
		t.Fatalf("public Products: %v", err)
	}
	if len(products) != 4 {
		t.Fatalf("public catalog products = %d, want 4", len(products))
	}
}
