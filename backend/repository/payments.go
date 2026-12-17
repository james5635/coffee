package repository

import (
	"context"
	"database/sql"

	"github.com/james5635/coffee/backend/db"
)

var _ PaymentRepository = (*Postgres)(nil)

type postgresPaymentTx struct{ queries *db.Queries }

func (tx *postgresPaymentTx) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	row, err := tx.queries.GetShopSettings(ctx)
	if err != nil {
		return db.ShopSetting{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresPaymentTx) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	row, err := tx.queries.GetOrderForUpdate(ctx, orderID)
	if err != nil {
		return db.Order{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresPaymentTx) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	row, err := tx.queries.GetCustomerByUserID(ctx, sql.NullInt64{Int64: userID, Valid: true})
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresPaymentTx) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	return tx.queries.GetOrderPaymentBalance(ctx, orderID)
}

func (tx *postgresPaymentTx) GetPaymentByExternalReference(ctx context.Context, ref sql.NullString) (db.Payment, error) {
	row, err := tx.queries.GetPaymentByExternalReference(ctx, ref)
	if err != nil {
		return db.Payment{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresPaymentTx) RecordSuccessfulPayment(ctx context.Context, params db.RecordSuccessfulPaymentParams) (db.Payment, error) {
	return tx.queries.RecordSuccessfulPayment(ctx, params)
}

func (tx *postgresPaymentTx) CreateRefund(ctx context.Context, params db.CreateRefundParams) (db.Payment, error) {
	return tx.queries.CreateRefund(ctx, params)
}

func (tx *postgresPaymentTx) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return tx.queries.CreateAuditLog(ctx, params)
}
