package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/james5635/coffee/backend/db"
)

var _ CustomerRepository = (*Postgres)(nil)

func (p *Postgres) ListCustomers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.Customer, error) {
	rows, err := p.queries.ListCustomers(ctx, db.ListCustomersParams{
		Q:          nullStringQ(q),
		PageSize:   pageSize,
		PageOffset: pageOffset,
	})
	if err != nil {
		return nil, err
	}
	customers := make([]db.Customer, 0, len(rows))
	for _, row := range rows {
		customers = append(customers, row)
	}
	return customers, nil
}

func (p *Postgres) GetCustomerByID(ctx context.Context, id int64) (db.Customer, error) {
	row, err := p.queries.GetCustomerByID(ctx, id)
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

// AnonymizeCustomer removes personal data from the customer record and the
// linked account while keeping orders and payments (BR-CUST-03).
// It returns ErrNotFound when no customer exists with the given id.
func (p *Postgres) AnonymizeCustomer(ctx context.Context, id int64) error {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin anonymize transaction: %w", err)
	}
	defer tx.Rollback()
	qtx := p.queries.WithTx(tx)
	if _, err := qtx.AnonymizeCustomer(ctx, id); err != nil {
		return mapQueryError(err)
	}
	if err := qtx.AnonymizeCustomerUser(ctx, id); err != nil {
		return err
	}
	if err := qtx.RevokeCustomerUserTokens(ctx, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit anonymize: %w", err)
	}
	return nil
}

func (p *Postgres) UpdateCustomerProfile(ctx context.Context, params db.UpdateCustomerProfileParams) (db.Customer, error) {
	row, err := p.queries.UpdateCustomerProfile(ctx, params)
	if err != nil {
		return db.Customer{}, err
	}
	return row, nil
}

func (p *Postgres) ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error) {
	rows, err := p.queries.ListCustomerOrders(ctx, db.ListCustomerOrdersParams{
		CustomerID: sql.NullInt64{Int64: customerID, Valid: true},
		Limit:      pageSize,
		Offset:     pageOffset,
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func nullStringQ(v string) sql.NullString {
	if v == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: v, Valid: true}
}
