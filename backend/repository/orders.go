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

func (p *Postgres) ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]db.Order, error) {
	return p.queries.ListOrders(ctx, db.ListOrdersParams{
		Status: nullStringQ(status), PageSize: pageSize, PageOffset: pageOffset,
	})
}

func (p *Postgres) ListOrderStatusHistory(ctx context.Context, orderID int64) ([]db.OrderStatusHistory, error) {
	return p.queries.ListOrderStatusHistory(ctx, orderID)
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

func (p *Postgres) ListPreparationAll(ctx context.Context) ([]db.Order, error) {
	return p.queries.ListPreparationAll(ctx)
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

func (tx *postgresOrderTx) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	return tx.queries.GetOrderPaymentBalance(ctx, orderID)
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

func (tx *postgresOrderTx) ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	return tx.queries.ListProductRecipes(ctx, productID)
}

func (tx *postgresOrderTx) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	return tx.queries.AddStockMovement(ctx, params)
}

func (tx *postgresOrderTx) GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	return tx.queries.GetInventoryItemByID(ctx, id)
}

func (tx *postgresOrderTx) ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error) {
	return tx.queries.ListOrderItems(ctx, orderID)
}

func (tx *postgresOrderTx) GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error) {
	// Lock the promotion row so concurrent orders cannot both pass the usage
	// limits (BR-PROMO-02).
	row, err := tx.queries.GetPromotionByCodeForUpdate(ctx, code)
	if err != nil {
		return db.Promotion{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) GetCustomerByID(ctx context.Context, id int64) (db.Customer, error) {
	row, err := tx.queries.GetCustomerByID(ctx, id)
	if err != nil {
		return db.Customer{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresOrderTx) CountPromotionUses(ctx context.Context, promotionID int64) (int32, error) {
	return tx.queries.CountPromotionUses(ctx, promotionID)
}

func (tx *postgresOrderTx) CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error) {
	return tx.queries.CountPromotionUsesByCustomer(ctx, db.CountPromotionUsesByCustomerParams{
		PromotionID: promotionID, CustomerID: sql.NullInt64{Int64: customerID, Valid: true},
	})
}

func (tx *postgresOrderTx) CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error) {
	return tx.queries.CreatePromotionUse(ctx, params)
}

func (tx *postgresOrderTx) CreateOrderStatusHistory(ctx context.Context, params db.CreateOrderStatusHistoryParams) (db.OrderStatusHistory, error) {
	return tx.queries.CreateOrderStatusHistory(ctx, params)
}

func (tx *postgresOrderTx) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return tx.queries.CreateAuditLog(ctx, params)
}

func (tx *postgresOrderTx) UpdatePendingOrderTotals(ctx context.Context, params db.UpdatePendingOrderTotalsParams) (db.Order, error) {
	row, err := tx.queries.UpdatePendingOrderTotals(ctx, params)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.Order{}, ErrConflict
		}
		return db.Order{}, err
	}
	return row, nil
}

func (tx *postgresOrderTx) PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error) {
	return tx.queries.PromotionUseExistsForOrder(ctx, orderID)
}
