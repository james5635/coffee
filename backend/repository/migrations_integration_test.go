package repository

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Covers `task db-reset`: every down migration must succeed on a database that
// contains QR payments (the current method code).
func TestGooseResetWithQRPayments(t *testing.T) {
	ctx := context.Background()
	pg, err := postgres.Run(ctx, "postgres:17-alpine@sha256:3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac",
		postgres.WithDatabase("coffee"),
		postgres.WithUsername("coffee"),
		postgres.WithPassword("coffee"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(90*time.Second),
		),
	)
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}
	t.Cleanup(func() { _ = pg.Terminate(context.Background()) })

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer conn.Close()

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set dialect: %v", err)
	}
	dir := filepath.Join("..", "db", "migrations")
	if err := goose.UpContext(ctx, conn, dir); err != nil {
		t.Fatalf("goose up: %v", err)
	}

	order, err := db.New(conn).CreateOrder(ctx, db.CreateOrderParams{
		OrderType: "dine_in", Subtotal: "10.00", DiscountAmount: "0.00",
		PromotionDiscount: "0.00", TaxAmount: "0.00", Total: "10.00",
		Currency: "USD", TaxRate: "0.0000",
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO payments (order_id, kind, status, method, amount) VALUES ($1, 'payment', 'succeeded', 'qr', '10.00')`,
		order.ID,
	); err != nil {
		t.Fatalf("insert qr payment: %v", err)
	}

	if err := goose.ResetContext(ctx, conn, dir); err != nil {
		t.Fatalf("goose reset with qr payment: %v", err)
	}
	var tables int
	if err := conn.QueryRowContext(ctx,
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name NOT IN ('goose_db_version')`,
	).Scan(&tables); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if tables != 0 {
		t.Fatalf("remaining tables after reset = %d, want 0", tables)
	}
}
