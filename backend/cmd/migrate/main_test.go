package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestMigrateRequiresDatabaseURL(t *testing.T) {
	if err := run(context.Background(), func(string) string { return "" }, defaultMigrationsDir); err == nil {
		t.Fatal("expected an error when DATABASE_URL is empty")
	}
}

// Covers deployment bootstrapping: migrations must be applied from scratch on
// a fresh database and remain idempotent on re-run.
func TestMigrateAppliesAllMigrations(t *testing.T) {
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
	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return dsn
		}
		return ""
	}
	dir := filepath.Join("..", "..", "db", "migrations")

	for i := 0; i < 2; i++ {
		if err := run(ctx, getenv, dir); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer conn.Close()

	var tables int
	if err := conn.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name IN ('products', 'orders', 'users', 'shop_settings')`).Scan(&tables); err != nil {
		t.Fatalf("check tables: %v", err)
	}
	if tables != 4 {
		t.Fatalf("core tables = %d, want 4", tables)
	}
}
