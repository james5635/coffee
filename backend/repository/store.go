package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/james5635/coffee/backend/db"
)

type Postgres struct {
	conn    *sql.DB
	queries *db.Queries
}

func NewPostgres(conn *sql.DB) (*Postgres, error) {
	if conn == nil {
		return nil, errors.New("postgres connection is required")
	}
	return &Postgres{conn: conn, queries: db.New(conn)}, nil
}

// inTx runs a mutation callback in a database transaction.
func (p *Postgres) inTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(p.queries.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) WithinOrderTx(ctx context.Context, fn func(OrderTx) error) error {
	if fn == nil {
		return errors.New("order transaction callback is required")
	}
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(&postgresOrderTx{queries: p.queries.WithTx(tx)}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit order transaction: %w", err)
	}
	return nil
}

func (p *Postgres) WithinPaymentTx(ctx context.Context, fn func(PaymentTx) error) error {
	if fn == nil {
		return errors.New("payment transaction callback is required")
	}
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin payment transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(&postgresPaymentTx{queries: p.queries.WithTx(tx)}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit payment transaction: %w", err)
	}
	return nil
}

func (p *Postgres) WithinReceivingTx(ctx context.Context, fn func(ReceivingTx) error) error {
	if fn == nil {
		return errors.New("receiving transaction callback is required")
	}
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin receiving transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(&postgresReceivingTx{queries: p.queries.WithTx(tx)}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit receiving transaction: %w", err)
	}
	return nil
}

type postgresReceivingTx struct{ queries *db.Queries }

func (tx *postgresReceivingTx) GetPurchaseOrderForUpdate(ctx context.Context, id int64) (db.PurchaseOrder, error) {
	return tx.queries.GetPurchaseOrderForUpdate(ctx, id)
}

func (tx *postgresReceivingTx) ListPurchaseOrderLinesForUpdate(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error) {
	return tx.queries.ListPurchaseOrderLinesForUpdate(ctx, purchaseOrderID)
}

func (tx *postgresReceivingTx) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	return tx.queries.AddStockMovement(ctx, params)
}

func (tx *postgresReceivingTx) ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error {
	return tx.queries.ReceivePurchaseOrderLine(ctx, params)
}

func (tx *postgresReceivingTx) UpdatePurchaseOrderStatus(ctx context.Context, params db.UpdatePurchaseOrderStatusParams) error {
	return tx.queries.UpdatePurchaseOrderStatus(ctx, params)
}

func (tx *postgresReceivingTx) GetInventoryItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	return tx.queries.GetInventoryItemByID(ctx, id)
}

func (tx *postgresReceivingTx) UpdateInventoryItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error) {
	return tx.queries.UpdateInventoryItem(ctx, params)
}

// ErrLastActiveAdmin signals that a role or status change would remove the
// final active administrator (BR-ACC-09).
var ErrLastActiveAdmin = errors.New("cannot remove the last active admin")

// guardLastActiveAdmin serializes operations that could remove an active admin
// by locking all active admin rows before counting them. Under READ COMMITTED,
// concurrent guard calls wait for the lock and then re-evaluate the count.
func guardLastActiveAdmin(ctx context.Context, q *db.Queries, userID int64, wouldRemoveAdmin bool) error {
	if !wouldRemoveAdmin {
		return nil
	}
	activeAdmins, err := q.LockActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("lock active admins: %w", err)
	}
	isActiveAdmin := false
	for _, id := range activeAdmins {
		if id == userID {
			isActiveAdmin = true
			break
		}
	}
	if !isActiveAdmin {
		return nil
	}
	count, err := q.CountActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("count active admins: %w", err)
	}
	if count <= 1 {
		return ErrLastActiveAdmin
	}
	return nil
}

func mapQueryError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	// Unique violations surface as conflicts so services can turn them into a
	// stable, friendly error code.
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		return ErrConflict
	}
	return err
}

func nullInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func nullTimePtr(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}
