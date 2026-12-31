package repository

import (
	"context"
	"database/sql"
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
	CreateProduct(ctx context.Context, params db.CreateProductParams) (db.Product, error)
	GetProductBySku(ctx context.Context, sku string) (db.Product, error)
	GetModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error)
	CreateModifierGroup(ctx context.Context, params db.CreateModifierGroupParams) (db.ModifierGroup, error)
	CreateModifier(ctx context.Context, params db.CreateModifierParams) (db.Modifier, error)
	AttachModifierGroup(ctx context.Context, params db.AttachModifierGroupParams) error
	SetProductImage(ctx context.Context, params db.SetProductImageParams) error
	GetProductByID(ctx context.Context, productID int64) (db.Product, error)
	UpdateCategory(ctx context.Context, params db.UpdateCategoryParams) (db.Category, error)
	UpdateProduct(ctx context.Context, params db.UpdateProductParams) (db.Product, error)
	ArchiveProduct(ctx context.Context, productID int64) error
	RestoreProduct(ctx context.Context, productID int64) error
	UpdateModifierGroup(ctx context.Context, params db.UpdateModifierGroupParams) (db.ModifierGroup, error)
	UpdateModifier(ctx context.Context, params db.UpdateModifierParams) (db.Modifier, error)
	UpdateModifierWithAudit(ctx context.Context, params db.UpdateModifierParams, audit db.CreateAuditLogParams) (db.Modifier, error)
	GetModifierByID(ctx context.Context, id int64) (db.Modifier, error)
	DetachModifierGroup(ctx context.Context, params db.DetachModifierGroupParams) error
	// Category lifecycle (FR-CAT-01).
	ListAllCategories(ctx context.Context) ([]db.Category, error)
	ArchiveCategory(ctx context.Context, id int64) error
	RestoreCategory(ctx context.Context, id int64) error
	// Staff product listing includes unavailable products (FR-PRD-03).
	ListStaffProducts(ctx context.Context) ([]db.Product, error)
	// Audited catalog mutations (BR-AUD-01).
	CreateProductWithAudit(ctx context.Context, params db.CreateProductParams, audit db.CreateAuditLogParams) (db.Product, error)
	UpdateProductWithAudit(ctx context.Context, params db.UpdateProductParams, audit db.CreateAuditLogParams) (db.Product, error)
	ArchiveProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error
	RestoreProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error
	SetProductImageWithAudit(ctx context.Context, params db.SetProductImageParams, audit db.CreateAuditLogParams) error
}

// LoginScreenRepository owns the login-screen backdrop images (BR-MEDIA-05).
type LoginScreenRepository interface {
	ListLoginScreenImages(ctx context.Context) ([]db.LoginScreenImage, error)
	GetActiveLoginScreenImage(ctx context.Context) (db.LoginScreenImage, error)
	GetLoginScreenImageByID(ctx context.Context, id int64) (db.LoginScreenImage, error)
	CreateLoginScreenImageWithAudit(ctx context.Context, params db.CreateLoginScreenImageParams, audit db.CreateAuditLogParams) (db.LoginScreenImage, error)
	SetActiveLoginScreenImageWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) (db.LoginScreenImage, error)
	DeleteLoginScreenImageWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) (db.LoginScreenImage, error)
}

// SettingsRepository owns the singleton shop settings row.
type SettingsRepository interface {
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	UpdateShopSettings(ctx context.Context, params db.UpdateShopSettingsParams) (db.ShopSetting, error)
	UpdateShopSettingsWithAudit(ctx context.Context, params db.UpdateShopSettingsParams, audit db.CreateAuditLogParams) (db.ShopSetting, error)
	EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error
}

// InventoryRepository exposes the generated inventory queries consumed by
// InventoryService.
type InventoryRepository interface {
	CreateSupplier(ctx context.Context, params db.CreateSupplierParams) (db.Supplier, error)
	GetSupplierByName(ctx context.Context, name string) (db.Supplier, error)
	CreateItem(ctx context.Context, params db.CreateInventoryItemParams) (db.InventoryItem, error)
	GetItemByName(ctx context.Context, name string) (db.InventoryItem, error)
	GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error)
	UpdateItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error)
	AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error)
	// AdjustStockWithAudit records a stock movement and its audit entry atomically.
	AdjustStockWithAudit(ctx context.Context, params db.AddStockMovementParams, audit db.CreateAuditLogParams) (db.AddStockMovementRow, error)
	HasStockMovement(ctx context.Context, params db.HasStockMovementParams) (bool, error)
	CreateRecipe(ctx context.Context, params db.CreateProductRecipeParams) error
	ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error)
	UpdateProductRecipe(ctx context.Context, params db.UpdateProductRecipeParams) error
	DeleteProductRecipe(ctx context.Context, productID, inventoryItemID int64) error
	GetSupplierByID(ctx context.Context, id int64) (db.Supplier, error)
	UpdateSupplier(ctx context.Context, params db.UpdateSupplierParams) (db.Supplier, error)
	ListAllSuppliers(ctx context.Context) ([]db.Supplier, error)
	// Read surfaces (admin).
	ListInventoryItems(ctx context.Context) ([]db.ListInventoryItemsRow, error)
	ListLowStockInventory(ctx context.Context) ([]db.ListLowStockInventoryRow, error)
	ListStockMovements(ctx context.Context, itemID int64, limit int32) ([]db.StockMovement, error)
	// Purchase orders.
	CreatePurchaseOrder(ctx context.Context, params db.CreatePurchaseOrderParams) (db.PurchaseOrder, error)
	GetPurchaseOrder(ctx context.Context, id int64) (db.PurchaseOrder, error)
	ListPurchaseOrders(ctx context.Context, limit, offset int32) ([]db.PurchaseOrder, error)
	UpdatePurchaseOrder(ctx context.Context, params db.UpdatePurchaseOrderParams) error
	UpdatePurchaseOrderStatus(ctx context.Context, id int64, status string) error
	// Purchase order lines.
	CreatePurchaseOrderLine(ctx context.Context, params db.CreatePurchaseOrderLineParams) (db.PurchaseOrderLine, error)
	GetPurchaseOrderLine(ctx context.Context, id int64) (db.PurchaseOrderLine, error)
	ListPurchaseOrderLines(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error)
	UpdatePurchaseOrderLine(ctx context.Context, params db.UpdatePurchaseOrderLineParams) error
	DeletePurchaseOrderLine(ctx context.Context, params db.DeletePurchaseOrderLineParams) error
	ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error
	// WithinReceivingTx runs purchase-order receiving atomically (BR-GEN-06).
	WithinReceivingTx(ctx context.Context, fn func(ReceivingTx) error) error
}

// ReceivingTx is the purchase-order receiving transaction surface. The
// ForUpdate reads lock the order and its lines for the duration of the
// transaction, so concurrent receipts serialize instead of both acting on
// the same previous received_quantity.
type ReceivingTx interface {
	GetPurchaseOrderForUpdate(ctx context.Context, id int64) (db.PurchaseOrder, error)
	ListPurchaseOrderLinesForUpdate(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error)
	AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error)
	ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error
	UpdatePurchaseOrderStatus(ctx context.Context, params db.UpdatePurchaseOrderStatusParams) error
	GetInventoryItemByID(ctx context.Context, id int64) (db.InventoryItem, error)
	UpdateInventoryItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error)
}

// OrderRepository exposes the generated order queries consumed by OrderService.
type OrderRepository interface {
	GetOrder(ctx context.Context, id int64) (db.Order, error)
	GetUserByID(ctx context.Context, userID int64) (db.User, error)
	ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]db.Order, error)
	ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error)
	ListOrderStatusHistory(ctx context.Context, orderID int64) ([]db.OrderStatusHistory, error)
	ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error)
	ListOrderItemModifiers(ctx context.Context, orderItemID int64) ([]db.OrderItemModifier, error)
	ListOrderPayments(ctx context.Context, orderID int64) ([]db.Payment, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	ListPreparationQueue(ctx context.Context) ([]db.Order, error)
	ListPreparationAll(ctx context.Context) ([]db.Order, error)
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error
	ListProductsOrdered(ctx context.Context) ([]db.ListProductsOrderedRow, error)
	WithinOrderTx(ctx context.Context, fn func(OrderTx) error) error
}

// OrderTx is the order-placement transaction surface.
type OrderTx interface {
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	GetCustomerByID(ctx context.Context, id int64) (db.Customer, error)
	GetOrCreateCustomer(ctx context.Context, userID int64) (db.Customer, error)
	GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error)
	ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error)
	CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error)
	AddOrderItem(ctx context.Context, params db.AddOrderItemParams) (db.OrderItem, error)
	AddOrderItemModifier(ctx context.Context, params db.AddOrderItemModifierParams) (db.OrderItemModifier, error)
	GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error)
	GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error)
	SetOrderStatus(ctx context.Context, orderID int64, expected, target string) (db.Order, error)
	ImportOrder(ctx context.Context, params db.ImportOrderParams) (db.Order, error)
	ImportPayment(ctx context.Context, params db.ImportPaymentParams) (db.Payment, error)
	DeleteReportDemoPayments(ctx context.Context) error
	DeleteReportDemoOrders(ctx context.Context) error
	// Inventory access used to consume recipe stock during order completion.
	ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error)
	AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error)
	GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error)
	ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error)
	// Promotion access used to apply a promotion during order placement.
	GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error)
	CountPromotionUses(ctx context.Context, promotionID int64) (int32, error)
	CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error)
	CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error)
	// Status history and audit are written in the same transaction as the
	// status change (BR-ORD-09, BR-AUD-01).
	CreateOrderStatusHistory(ctx context.Context, params db.CreateOrderStatusHistoryParams) (db.OrderStatusHistory, error)
	CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error)
	UpdatePendingOrderTotals(ctx context.Context, params db.UpdatePendingOrderTotalsParams) (db.Order, error)
	PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error)
}

// PromotionRepository exposes the promotion queries consumed by PromotionService
// and used inside the order placement transaction.
type PromotionRepository interface {
	CreatePromotion(ctx context.Context, params db.CreatePromotionParams) (db.Promotion, error)
	GetPromotionByID(ctx context.Context, id int64) (db.Promotion, error)
	GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error)
	ListPromotions(ctx context.Context, isActive *bool, pageSize, pageOffset int32) ([]db.Promotion, error)
	ListActivePublicPromotions(ctx context.Context) ([]db.Promotion, error)
	UpdatePromotion(ctx context.Context, params db.UpdatePromotionParams) (db.Promotion, error)
	DeactivatePromotion(ctx context.Context, id int64) error
	CountPromotionUses(ctx context.Context, promotionID int64) (int32, error)
	CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error)
	PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error)
	CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error)
	// Audited mutations write the change and its audit entry atomically (BR-AUD-01).
	CreatePromotionWithAudit(ctx context.Context, params db.CreatePromotionParams, audit db.CreateAuditLogParams) (db.Promotion, error)
	UpdatePromotionWithAudit(ctx context.Context, params db.UpdatePromotionParams, audit db.CreateAuditLogParams) (db.Promotion, error)
	DeactivatePromotionWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error
}

// ExpenseRepository exposes the expense queries consumed by ExpenseService.
type ExpenseRepository interface {
	CreateExpense(ctx context.Context, params db.CreateExpenseParams) (db.Expense, error)
	GetExpenseByID(ctx context.Context, id int64) (db.Expense, error)
	ListExpenses(ctx context.Context, category string, startDate, endDate string, pageSize, pageOffset int32) ([]db.Expense, error)
	UpdateExpense(ctx context.Context, params db.UpdateExpenseParams) (db.Expense, error)
	DeleteExpense(ctx context.Context, id int64) error
	CreateExpenseWithAudit(ctx context.Context, params db.CreateExpenseParams, audit db.CreateAuditLogParams) (db.Expense, error)
	UpdateExpenseWithAudit(ctx context.Context, params db.UpdateExpenseParams, audit db.CreateAuditLogParams) (db.Expense, error)
	DeleteExpenseWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error
}

// EmployeeRepository exposes the employee (staff user) queries consumed by
// EmployeeService.
type EmployeeRepository interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	ListEmployees(ctx context.Context) ([]db.ListEmployeesRow, error)
	GetEmployeeByID(ctx context.Context, id int64) (db.GetEmployeeByIDRow, error)
	SetEmployeeActive(ctx context.Context, id int64, isActive bool) error
	UpdateEmployeeProfile(ctx context.Context, params db.UpdateEmployeeProfileParams) (db.UpdateEmployeeProfileRow, error)
	CountActiveAdmins(ctx context.Context) (int32, error)
	RevokeAllRefreshTokensForUser(ctx context.Context, userID int64) error
	GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error)
	AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error
	RemoveRoleFromUser(ctx context.Context, params db.RemoveRoleFromUserParams) error
	ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error)
	ListRoles(ctx context.Context) ([]db.Role, error)
	ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error
	UpdateEmployeeProfileWithAudit(ctx context.Context, params db.UpdateEmployeeProfileParams, audit db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error)
	// WithinEmployeeTx runs employee creation (account, role and profile)
	// atomically in one transaction (BR-GEN-06).
	WithinEmployeeTx(ctx context.Context, fn func(EmployeeTx) error) error
}

// EmployeeTx is the employee-creation transaction surface. Every method
// runs on the same database transaction, so a failure in any step rolls
// back the whole employee creation.
type EmployeeTx interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error)
	CreateUserWithRoleAndAudit(ctx context.Context, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error)
	ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error
	ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error)
	UpdateEmployeeProfileWithAudit(ctx context.Context, params db.UpdateEmployeeProfileParams, audit db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error)
	GetEmployeeByID(ctx context.Context, id int64) (db.GetEmployeeByIDRow, error)
}

// CustomerRepository exposes the customer queries consumed by CustomerService.
type CustomerRepository interface {
	ListCustomers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.Customer, error)
	GetCustomerByID(ctx context.Context, id int64) (db.Customer, error)
	AnonymizeCustomer(ctx context.Context, id int64) error
	UpdateCustomerProfile(ctx context.Context, params db.UpdateCustomerProfileParams) (db.Customer, error)
	ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error)
}

// AuditRepository exposes the audit log queries consumed by the audit helper.
type AuditRepository interface {
	CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error)
	ListAuditLogs(ctx context.Context, filter AuditFilter) ([]db.AuditLog, error)
}

// AuditFilter narrows an audit log listing.
type AuditFilter struct {
	Entity     string
	ActorID    *int64
	From       *time.Time
	To         *time.Time
	PageSize   int32
	PageOffset int32
}

// PaymentRepository exposes the payment transaction surface consumed by PaymentService.
type PaymentRepository interface {
	WithinPaymentTx(ctx context.Context, fn func(PaymentTx) error) error
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
}

// PaymentTx is the payment/refund transaction surface.
type PaymentTx interface {
	GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error)
	GetShopSettings(ctx context.Context) (db.ShopSetting, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error)
	GetPaymentByExternalReference(ctx context.Context, ref sql.NullString) (db.Payment, error)
	RecordSuccessfulPayment(ctx context.Context, params db.RecordSuccessfulPaymentParams) (db.Payment, error)
	CreateRefund(ctx context.Context, params db.CreateRefundParams) (db.Payment, error)
	CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error)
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
	// Range and dashboard figures.
	PeriodDiscounts(ctx context.Context, start, end time.Time) (string, error)
	SalesTrendRange(ctx context.Context, start, end time.Time, timezone string) ([]db.SalesTrendRangeRow, error)
	OrderCountsByStatus(ctx context.Context, start, end time.Time) ([]db.OrderCountsByStatusRow, error)
	OpenOrderCount(ctx context.Context) (int32, error)
	RecentOrders(ctx context.Context, limit int32) ([]db.Order, error)
	PreparationQueueCount(ctx context.Context) (int32, error)
	OldestWaitingOrder(ctx context.Context) (db.Order, error)
	ExpenseTotal(ctx context.Context, start, end time.Time) (string, error)
	PurchaseCostTotal(ctx context.Context, start, end time.Time) (string, error)
	ProductConsumption(ctx context.Context, start, end time.Time) ([]db.ProductConsumptionRow, error)
	StockMovementsInRange(ctx context.Context, start, end time.Time, limit int32) ([]db.StockMovement, error)
}

// AuthRepository is the repository-layer auth surface consumed by AuthService.
type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetUserByID(ctx context.Context, userID int64) (db.User, error)
	ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error)
	ListRoles(ctx context.Context) ([]db.Role, error)
	ListRolePermissions(ctx context.Context, roleID int64) ([]db.Permission, error)
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error)
	GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error)
	UpdateUserProfile(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error)
	UpdateUserPassword(ctx context.Context, params db.UpdateUserPasswordParams) (db.User, error)
	AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error
	InsertRefreshToken(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenID int64) error
	ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.ListUsersRow, error)
	SetUserActive(ctx context.Context, id int64, isActive bool) error
	RemoveRoleFromUser(ctx context.Context, params db.RemoveRoleFromUserParams) error
	CountActiveAdmins(ctx context.Context) (int32, error)
	RevokeAllRefreshTokensForUser(ctx context.Context, userID int64) error
	CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error)
	GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error)
	UpdateCustomerProfile(ctx context.Context, params db.UpdateCustomerProfileParams) (db.Customer, error)
	ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error
	SetUserActiveWithAudit(ctx context.Context, userID int64, isActive bool, audit db.CreateAuditLogParams) error
	UpdateUserProfileWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error)
	// UpdateUserProfileAndCustomer updates the account profile and its linked
	// customer record (when one exists) in one transaction.
	UpdateUserProfileAndCustomer(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error)
	// UpdateUserProfileAndCustomerWithAudit is the audited form of the above.
	UpdateUserProfileAndCustomerWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error)
	CreateUserWithRole(ctx context.Context, params db.CreateUserParams, roleID int64) (db.User, error)
	CreateUserWithRoleAndAudit(ctx context.Context, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error)
	// RotateRefreshToken revokes the refresh token with the given ID and inserts
	// a new refresh token for the user in a single transaction. If either
	// operation fails the transaction is rolled back, so a user is never left
	// with a revoked token and no replacement.
	RotateRefreshToken(ctx context.Context, tokenID int64, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error)
}
