// Command seed inserts (or removes) the local demo dataset and syncs the
// bundled product images with SeaweedFS.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/james5635/coffee/backend/storage"
)

const defaultDatabaseURL = "postgres://coffee:coffee@localhost:5432/coffee?sslmode=disable"

func main() {
	skipImages := flag.Bool("skip-images", false, "do not sync product images with object storage")
	flag.Parse()

	if err := run(context.Background(), *skipImages); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, skipImages bool) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultDatabaseURL
	}
	conn, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer conn.Close()
	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	objects, err := openObjectStore(ctx, skipImages)
	if err != nil {
		return err
	}
	return Seed(ctx, conn, objects)
}

// openObjectStore returns nil when images are skipped or storage is not
// configured; seeding then proceeds without touching object storage.
func openObjectStore(ctx context.Context, skip bool) (*storage.Store, error) {
	if skip {
		return nil, nil
	}
	cfg, err := storage.ConfigFromEnv(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: object storage not configured, skipping images:", err)
		return nil, nil
	}
	store := storage.New(cfg)
	if err := store.EnsureBucket(ctx); err != nil {
		return nil, err
	}
	return store, nil
}
