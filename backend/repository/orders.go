package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/james5635/coffee/backend/db"
)

var _ OrderRepository = (*Postgres)(nil)

func (p *Postgres) GetOrder(ctx context.Context, id int64) (db.Order, error) {
	row, err := p.queries.GetOrderByID(ctx, id)
	if err != nil {
		return db.Order{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error) {
	return p.queries.ListOrderItems(ctx, orderID)
}

func (p *Postgres) ListOrderItemModifiers(ctx context.Context, orderItemID int64) ([]db.OrderItemModifier, error) {
	return p.queries.ListOrderItemModifiers(ctx, orderItemID)
}

func (p *Postgres) ListOrderPayments(ctx context.Context, orderID int64) ([]db.Payment, error) {
	return p.queries.ListOrderPayments(ctx, orderID)
}

func (p *Postgres) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	row, err := p.queries.GetCustomerByUserID(ctx, sql.NullInt64{Int64: userID, Valid: true})
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListPreparationQueue(ctx context.Context) ([]db.Order, error) {
	return p.queries.ListPreparationQueue(ctx)
}

func (p *Postgres) EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error {
	return p.queries.EnsureShopSettings(ctx, params)
}

func (p *Postgres) ListProductsOrdered(ctx context.Context) ([]db.ListProductsOrderedRow, error) {
	return p.queries.ListProductsOrdered(ctx)
}

type postgresOrderTx struct{ queries *db.Queries }

func (tx *postgresOrderTx) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	row, err := tx.queries.GetCustomerByUserID(ctx, sql.NullInt64{Int64: userID, Valid: true})
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	row, err := tx.queries.GetShopSettings(ctx)
	if err != nil {
		return db.ShopSetting{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) GetOrCreateCustomer(ctx context.Context, userID int64) (db.Customer, error) {
	row, err := tx.queries.GetOrCreateCustomerForUser(ctx, userID)
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error) {
	row, err := tx.queries.GetSellableProduct(ctx, productID)
	if err != nil {
		return db.GetSellableProductRow{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error) {
	return tx.queries.ListProductModifierGroups(ctx, productID)
}

func (tx *postgresOrderTx) CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
	return tx.queries.CreateOrder(ctx, params)
}

func (tx *postgresOrderTx) AddOrderItem(ctx context.Context, params db.AddOrderItemParams) (db.OrderItem, error) {
	return tx.queries.AddOrderItem(ctx, params)
}

func (tx *postgresOrderTx) AddOrderItemModifier(ctx context.Context, params db.AddOrderItemModifierParams) (db.OrderItemModifier, error) {
	return tx.queries.AddOrderItemModifier(ctx, params)
}

func (tx *postgresOrderTx) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	row, err := tx.queries.GetOrderForUpdate(ctx, orderID)
	if err != nil {
		return db.Order{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) ImportOrder(ctx context.Context, params db.ImportOrderParams) (db.Order, error) {
	return tx.queries.ImportOrder(ctx, params)
}

func (tx *postgresOrderTx) ImportPayment(ctx context.Context, params db.ImportPaymentParams) (db.Payment, error) {
	return tx.queries.ImportPayment(ctx, params)
}

func (tx *postgresOrderTx) DeleteReportDemoPayments(ctx context.Context) error {
	return tx.queries.DeleteReportDemoPayments(ctx)
}

func (tx *postgresOrderTx) DeleteReportDemoOrders(ctx context.Context) error {
	return tx.queries.DeleteReportDemoOrders(ctx)
}

func (tx *postgresOrderTx) SetOrderStatus(ctx context.Context, orderID int64, expected, target string) (db.Order, error) {
	row, err := tx.queries.UpdateOrderStatusIfCurrent(ctx, db.UpdateOrderStatusIfCurrentParams{
		ID: orderID, Status: target, Status_2: expected,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.Order{}, ErrConflict
		}
		return db.Order{}, fmt.Errorf("update order status: %w", err)
	}
	return row, nil
}
