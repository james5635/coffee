// Package testutil provides shared test infrastructure. It is imported only
// by test files.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// postgresImage matches the local Compose image so no pull is needed.
const postgresImage = "postgres:17-alpine@sha256:3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac"

var (
	once      sync.Once
	sharedDB  *sql.DB
	container *postgres.PostgresContainer
	startErr  error
)

// Postgres returns a fully migrated PostgreSQL database running in a
// Testcontainers container. The container starts once per test binary; call
// Terminate from TestMain to stop it. Tests are skipped when Docker or the
// container is unavailable, matching the previous "skip without a database"
// behaviour.
func Postgres(t *testing.T) *sql.DB {
	t.Helper()
	once.Do(func() { sharedDB, container, startErr = start(context.Background()) })
	if startErr != nil {
		t.Skipf("skipping integration test: %v", startErr)
	}
	return sharedDB
}

// Terminate stops the shared container and closes the database. Call it from
// TestMain after m.Run.
func Terminate() {
	if sharedDB != nil {
		_ = sharedDB.Close()
	}
	if container != nil {
		_ = container.Terminate(context.Background())
	}
}

func start(ctx context.Context) (*sql.DB, *postgres.PostgresContainer, error) {
	pg, err := postgres.Run(ctx, postgresImage,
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
		return nil, nil, fmt.Errorf("start postgres container: %w", err)
	}
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pg.Terminate(ctx)
		return nil, nil, fmt.Errorf("postgres connection string: %w", err)
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = pg.Terminate(ctx)
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		_ = pg.Terminate(ctx)
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}
	if err := migrate(conn); err != nil {
		_ = conn.Close()
		_ = pg.Terminate(ctx)
		return nil, nil, fmt.Errorf("migrate database: %w", err)
	}
	return conn, pg, nil
}

// migrate applies every Goose migration to the fresh container.
func migrate(conn *sql.DB) error {
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(conn, migrationsDir())
}

// migrationsDir locates backend/db/migrations relative to this source file.
func migrationsDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "db/migrations"
	}
	return filepath.Join(filepath.Dir(file), "..", "db", "migrations")
}
