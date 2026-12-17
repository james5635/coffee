package service

import (
	"context"

	"github.com/james5635/coffee/backend/db"
)

type MenuService interface {
	Categories(context.Context) ([]db.Category, error)
	Products(context.Context, *int64) ([]ProductView, error)
	CreateCategory(ctx context.Context, name, description string, sortOrder int32) (db.Category, error)
	CategoryByName(ctx context.Context, name string) (db.Category, error)
	CreateProduct(ctx context.Context, input CreateProductInput) (db.CreateProductRow, error)
	ProductBySku(ctx context.Context, sku string) (db.Product, error)
	CreateModifierGroup(ctx context.Context, name string, minSelections, maxSelections int32, required bool) (db.ModifierGroup, error)
	ModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error)
	AddModifier(ctx context.Context, groupID int64, name, priceDelta string, sortOrder int32) (db.Modifier, error)
	AttachModifierGroup(ctx context.Context, productID, groupID int64, sortOrder int32) error
	SetProductImage(ctx context.Context, productID int64, imageURL string) error
}

type OrderService interface {
	PlaceOrder(context.Context, PlaceOrderInput) (OrderView, error)
	GetOrder(context.Context, int64) (OrderView, error)
	PreparationQueue(context.Context) ([]OrderView, error)
	AdvanceStatus(context.Context, int64, string) (OrderView, error)
	ImportReportDemo(context.Context) error
}

type PaymentService interface {
	RecordPayment(context.Context, RecordPaymentInput) (db.Payment, error)
	IssueRefund(context.Context, IssueRefundInput) (db.Payment, error)
}

type InventoryService interface {
	CreateSupplier(ctx context.Context, name string, notes *string) (db.Supplier, error)
	SupplierByName(ctx context.Context, name string) (db.Supplier, error)
	CreateItem(ctx context.Context, input CreateInventoryItemInput) (db.InventoryItem, error)
	ItemByName(ctx context.Context, name string) (db.InventoryItem, error)
	AddStock(ctx context.Context, itemID int64, quantity, reason, note string) (db.AddStockMovementRow, error)
	CreateRecipe(ctx context.Context, productID, itemID int64, quantity string) error
	StockMovementExists(ctx context.Context, itemID int64, note string) (bool, error)
}
