package repository

import (
	"context"

	"github.com/james5635/coffee/backend/db"
)

var _ PaymentRepository = (*Postgres)(nil)

type postgresPaymentTx struct{ queries *db.Queries }

func (tx *postgresPaymentTx) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	row, err := tx.queries.GetOrderForUpdate(ctx, orderID)
	if err != nil {
		return db.Order{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresPaymentTx) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	return tx.queries.GetOrderPaymentBalance(ctx, orderID)
}

func (tx *postgresPaymentTx) RecordSuccessfulPayment(ctx context.Context, params db.RecordSuccessfulPaymentParams) (db.Payment, error) {
	return tx.queries.RecordSuccessfulPayment(ctx, params)
}

func (tx *postgresPaymentTx) CreateRefund(ctx context.Context, params db.CreateRefundParams) (db.Payment, error) {
	return tx.queries.CreateRefund(ctx, params)
}
