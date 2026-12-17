package repository

import (
	"context"
	"errors"
	"time"

	"github.com/james5635/coffee/backend/db"
)

var (
	ErrNotFound = errors.New("repository: not found")
	ErrConflict = errors.New("repository: conflict")
)

// MenuRepository exposes the generated menu queries consumed by MenuService.
type MenuRepository interface {
	ListCategories(ctx context.Context) ([]db.Category, error)
	ListProducts(ctx context.Context, categoryID *int64) ([]db.Product, error)
	GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error)
	ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error)
	CreateCategory(ctx context.Context, params db.CreateCategoryParams) (db.Category, error)
	GetCategoryByName(ctx context.Context, name string) (db.Category, error)
	CreateProduct(ctx context.Context, params db.CreateProductParams) (db.CreateProductRow, error)
	GetProductBySku(ctx context.Context, sku string) (db.Product, error)
	GetModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error)
	CreateModifierGroup(ctx context.Context, params db.CreateModifierGroupParams) (db.ModifierGroup, error)
	CreateModifier(ctx context.Context, params db.CreateModifierParams) (db.Modifier, error)
	AttachModifierGroup(ctx context.Context, params db.AttachModifierGroupParams) error
	SetProductImage(ctx context.Context, params db.SetProductImageParams) error
}

// InventoryRepository exposes the generated inventory queries consumed by
// InventoryService.
type InventoryRepository interface {
	CreateSupplier(ctx context.Context, params db.CreateSupplierParams) (db.Supplier, error)
	GetSupplierByName(ctx context.Context, name string) (db.Supplier, error)
	CreateItem(ctx context.Context, params db.CreateInventoryItemParams) (db.InventoryItem, error)
	GetItemByName(ctx context.Context, name string) (db.InventoryItem, error)
	AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error)
	HasStockMovement(ctx context.Context, params db.HasStockMovementParams) (bool, error)
	CreateRecipe(ctx context.Context, params db.CreateProductRecipeParams) error
}

// OrderRepository exposes the generated order queries consumed by OrderService.
type OrderRepository interface {
	GetOrder(ctx context.Context, id int64) (db.Order, error)
	ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error)
	ListOrderItemModifiers(ctx context.Context, orderItemID int64) ([]db.OrderItemModifier, error)
	ListOrderPayments(ctx context.Context, orderID int64) ([]db.Payment, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	ListPreparationQueue(ctx context.Context) ([]db.Order, error)
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error
	ListProductsOrdered(ctx context.Context) ([]db.ListProductsOrderedRow, error)
	WithinOrderTx(ctx context.Context, fn func(OrderTx) error) error
}

// OrderTx is the order-placement transaction surface.
type OrderTx interface {
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	GetOrCreateCustomer(ctx context.Context, userID int64) (db.Customer, error)
	GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error)
	ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error)
	CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error)
	AddOrderItem(ctx context.Context, params db.AddOrderItemParams) (db.OrderItem, error)
	AddOrderItemModifier(ctx context.Context, params db.AddOrderItemModifierParams) (db.OrderItemModifier, error)
	GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error)
	SetOrderStatus(ctx context.Context, orderID int64, expected, target string) (db.Order, error)
	ImportOrder(ctx context.Context, params db.ImportOrderParams) (db.Order, error)
	ImportPayment(ctx context.Context, params db.ImportPaymentParams) (db.Payment, error)
	DeleteReportDemoPayments(ctx context.Context) error
	DeleteReportDemoOrders(ctx context.Context) error
}

// PaymentRepository exposes the payment transaction surface consumed by PaymentService.
type PaymentRepository interface {
	WithinPaymentTx(ctx context.Context, fn func(PaymentTx) error) error
}

// PaymentTx is the payment/refund transaction surface.
type PaymentTx interface {
	GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error)
	GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error)
	RecordSuccessfulPayment(ctx context.Context, params db.RecordSuccessfulPaymentParams) (db.Payment, error)
	CreateRefund(ctx context.Context, params db.CreateRefundParams) (db.Payment, error)
}

// ReportsRepository is the read-only sales reports surface consumed by
// ReportsService. It returns generated sqlc row types; ReportsService
// assembles them into the dashboard payload.
type ReportsRepository interface {
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	PeriodTotals(ctx context.Context, start, end time.Time) (db.PeriodTotalsRow, error)
	PeriodOrderCount(ctx context.Context, start, end time.Time) (int64, error)
	SalesTrend(ctx context.Context, timezone string, days int32) ([]db.SalesTrendRow, error)
	TopItems(ctx context.Context, start, end time.Time, limit int32) ([]db.TopItemsRow, error)
	HourlyOrderCounts(ctx context.Context, start, end time.Time, timezone string) ([]db.HourlyOrderCountsRow, error)
	PaymentMethodTotals(ctx context.Context, start, end time.Time) ([]db.PaymentMethodTotalsRow, error)
	RefundTotals(ctx context.Context, start, end time.Time) (db.RefundTotalsRow, error)
	RecentRefunds(ctx context.Context, limit int32) ([]db.RecentRefundsRow, error)
}

// AuthRepository is the repository-layer auth surface consumed by AuthService.
type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetUserByID(ctx context.Context, userID int64) (db.User, error)
	ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error)
	ListRolePermissions(ctx context.Context, roleID int64) ([]db.Permission, error)
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error)
	GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error)
	AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error
	InsertRefreshToken(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenID int64) error
	// RotateRefreshToken revokes the refresh token with the given ID and inserts
	// a new refresh token for the user in a single transaction. If either
	// operation fails the transaction is rolled back, so a user is never left
	// with a revoked token and no replacement.
	RotateRefreshToken(ctx context.Context, tokenID int64, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error)
}
