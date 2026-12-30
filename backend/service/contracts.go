package service

import (
	"context"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

type MenuService interface {
	Categories(ctx context.Context, includeInactive bool, pageSize, pageOffset int32) ([]db.Category, error)
	Products(ctx context.Context, categoryID *int64, includeUnavailable bool, pageSize, pageOffset int32) ([]ProductView, error)
	ProductByID(ctx context.Context, id int64) (db.Product, error)
	Product(ctx context.Context, id int64) (ProductView, error)
	ArchiveCategory(ctx context.Context, id int64) (db.Category, error)
	RestoreCategory(ctx context.Context, id int64) (db.Category, error)
	CreateCategory(ctx context.Context, name, description string, sortOrder int32) (db.Category, error)
	CategoryByName(ctx context.Context, name string) (db.Category, error)
	UpdateCategory(ctx context.Context, id int64, name, description string, sortOrder int32, isActive bool) (db.Category, error)
	CreateProduct(ctx context.Context, input CreateProductInput) (db.Product, error)
	UpdateProduct(ctx context.Context, id int64, input UpdateProductInput) (db.Product, error)
	ProductBySku(ctx context.Context, sku string) (db.Product, error)
	ArchiveProduct(ctx context.Context, productID int64) (db.Product, error)
	RestoreProduct(ctx context.Context, productID int64) (db.Product, error)
	CreateModifierGroup(ctx context.Context, name string, minSelections, maxSelections int32, required bool) (db.ModifierGroup, error)
	ModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error)
	UpdateModifierGroup(ctx context.Context, id int64, name string, minSelections, maxSelections int32, required, isActive bool) (db.ModifierGroup, error)
	AddModifier(ctx context.Context, groupID int64, name, priceDelta string, sortOrder int32) (db.Modifier, error)
	UpdateModifier(ctx context.Context, id int64, name, priceDelta string, sortOrder int32, isAvailable bool) (db.Modifier, error)
	AttachModifierGroup(ctx context.Context, productID, groupID int64, sortOrder int32) error
	DetachModifierGroup(ctx context.Context, productID, groupID int64) error
	SetProductImage(ctx context.Context, productID int64, imageURL string) error
}

// UpdateProductInput is the admin payload for updating an existing product.
type UpdateProductInput struct {
	CategoryID  *int64
	Name        string
	Description string
	Price       string
	SKU         string
	IsAvailable bool
}

type OrderService interface {
	PlaceOrder(context.Context, PlaceOrderInput) (OrderView, error)
	GetOrder(context.Context, int64) (OrderView, error)
	ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]OrderView, error)
	MyOrders(ctx context.Context, pageSize, pageOffset int32) ([]OrderView, error)
	PreparationQueue(ctx context.Context, includeReady bool) ([]OrderView, error)
	AdvanceStatus(context.Context, int64, string) (OrderView, error)
	ApplyPromotion(context.Context, int64, string) (OrderView, error)
	ApplyManualDiscount(context.Context, int64, string, string) (OrderView, error)
	CompleteOrder(context.Context, int64, *string) (OrderView, error)
	Receipt(context.Context, int64) (Receipt, error)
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
	CreateRecipe(ctx context.Context, productID, itemID int64, quantity, yield_, preparationInstructions string) error
	StockMovementExists(ctx context.Context, itemID int64, note string) (bool, error)
	// Ingredient CRUD: update an ingredient (unit is fixed at creation).
	UpdateItem(ctx context.Context, id int64, name, unitCost string, supplierID *int64, lowStockThreshold *string, isActive *bool) (db.InventoryItem, error)
	// Reads (admin).
	ListItems(ctx context.Context) ([]db.ListInventoryItemsRow, error)
	LowStockItems(ctx context.Context) ([]db.ListLowStockInventoryRow, error)
	StockMovements(ctx context.Context, itemID int64, limit int32) ([]db.StockMovement, error)
	GetItem(ctx context.Context, id int64) (db.InventoryItem, error)
	// Recipe lifecycle: yield (>= 1) and optional preparation instructions (BR-RCP-02).
	UpdateRecipe(ctx context.Context, productID, itemID int64, quantity, yield_, preparationInstructions string) error
	DeleteRecipe(ctx context.Context, productID, itemID int64) error
	ListRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error)
	// Supplier CRUD (admin only).
	UpdateSupplier(ctx context.Context, id int64, name, contactName, email, phone, notes string, isActive bool) (db.Supplier, error)
	SetSupplierActive(ctx context.Context, id int64, active bool) error
	ListSuppliers(ctx context.Context) ([]db.Supplier, error)
	GetSupplier(ctx context.Context, id int64) (db.Supplier, error)
	// Manual stock adjustment: reason required, admin role (BR-INV-04).
	AdjustStock(ctx context.Context, itemID int64, quantity, reason, note string) (db.AddStockMovementRow, error)
	// Purchase order lifecycle (BR-PUR-02 / BR-PUR-03).
	CreatePurchaseOrder(ctx context.Context, supplierID int64, notes string, createdBy int64) (db.PurchaseOrder, error)
	GetPurchaseOrder(ctx context.Context, id int64) (db.PurchaseOrder, error)
	GetPurchaseOrderLine(ctx context.Context, id int64) (db.PurchaseOrderLine, error)
	ListPurchaseOrderLines(ctx context.Context, orderID int64) ([]db.PurchaseOrderLine, error)
	ListPurchaseOrders(ctx context.Context, pageSize, pageOffset int32) ([]db.PurchaseOrder, error)
	UpdatePurchaseOrder(ctx context.Context, id int64, supplierID *int64, notes *string) error
	OrderPurchaseOrder(ctx context.Context, id int64) error
	CancelPurchaseOrder(ctx context.Context, id int64) error
	CreatePurchaseOrderLine(ctx context.Context, orderID, itemID int64, quantity, unitCost string) (db.PurchaseOrderLine, error)
	UpdatePurchaseOrderLine(ctx context.Context, orderID, lineID int64, quantity, unitCost *string) error
	DeletePurchaseOrderLine(ctx context.Context, orderID, lineID int64) error
	// Receiving: partial allowed, never over-receives, stock exactly once (BR-PUR-04 / BR-INV-05).
	ReceivePurchaseOrder(ctx context.Context, id int64, receipts []PurchaseOrderLineReceipt) error
	// Stock consumption during order completion (BR-INV-03).
	ConsumeRecipeStock(ctx context.Context, tx repository.OrderTx, orderID int64, orderNumber string, recordedBy int64, items []db.OrderItem) error
}

// PurchaseOrderLineReceipt is the received quantity for a single purchase order line.
type PurchaseOrderLineReceipt struct {
	LineID           int64
	ReceivedQuantity string
}

type PromotionService interface {
	CreatePromotion(ctx context.Context, input CreatePromotionInput) (db.Promotion, error)
	GetPromotion(ctx context.Context, id int64) (db.Promotion, error)
	ListPromotions(ctx context.Context, isActive *bool, pageSize, pageOffset int32) ([]db.Promotion, error)
	ListActivePublicPromotions(ctx context.Context) ([]db.Promotion, error)
	UpdatePromotion(ctx context.Context, id int64, input UpdatePromotionInput) (db.Promotion, error)
	DeactivatePromotion(ctx context.Context, id int64) error
	// ApplyPromotion validates a promotion code against a subtotal and returns
	// the promotion and the discount amount (cents). The discount is capped at
	// the subtotal so it can never make it negative (BR-PRICE-03).
	ApplyPromotion(ctx context.Context, code string, subtotal Money, customerID *int64) (db.Promotion, Money, error)
}

type ExpenseService interface {
	CreateExpense(ctx context.Context, input CreateExpenseInput) (db.Expense, error)
	GetExpense(ctx context.Context, id int64) (db.Expense, error)
	ListExpenses(ctx context.Context, category string, startDate, endDate string, pageSize, pageOffset int32) ([]db.Expense, error)
	UpdateExpense(ctx context.Context, id int64, input UpdateExpenseInput) (db.Expense, error)
	DeleteExpense(ctx context.Context, id int64) error
}

type EmployeeService interface {
	ListEmployees(ctx context.Context) ([]EmployeeView, error)
	GetEmployee(ctx context.Context, id int64) (EmployeeView, error)
	CreateEmployee(ctx context.Context, input CreateEmployeeInput) (EmployeeView, error)
	UpdateEmployee(ctx context.Context, id int64, input UpdateEmployeeInput) (EmployeeView, error)
	UpdateEmployeeRole(ctx context.Context, id int64, role string) (EmployeeView, error)
	DeactivateEmployee(ctx context.Context, id int64, actorID int64) error
}

// CreateEmployeeInput creates a staff user together with the employment record
// (FR-EMP-02).
type CreateEmployeeInput struct {
	Email       string
	Password    string
	DisplayName string
	Phone       string
	Position    string
	HireDate    string
	Role        string
}

type CustomerService interface {
	ListCustomers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.Customer, error)
	GetCustomer(ctx context.Context, id int64) (db.Customer, error)
	UpdateCustomerProfile(ctx context.Context, id int64, input UpdateCustomerProfileInput) (db.Customer, error)
	AnonymizeCustomer(ctx context.Context, id int64) error
	ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error)
}

// EmployeeView is a staff user with their employment profile fields.
type EmployeeView struct {
	ID          int64
	Email       string
	DisplayName string
	Phone       string
	Position    string
	HireDate    string
	IsActive    bool
	Role        string
	CreatedAt   time.Time
}

// CreatePromotionInput is the admin payload for creating a promotion.
type CreatePromotionInput struct {
	Code            string
	Name            string
	Description     string
	Type            string // "percentage" or "fixed"
	Value           string // decimal string
	MinSubtotal     string // decimal string
	MaxDiscount     *string
	TotalUses       *int32
	UsesPerCustomer *int32
	IsActive        bool
	StartsAt        time.Time
	EndsAt          *time.Time
}

// UpdatePromotionInput is the admin payload for updating a promotion.
type UpdatePromotionInput struct {
	Code            *string
	Name            *string
	Description     *string
	Type            *string
	Value           *string
	MinSubtotal     *string
	MaxDiscount     *string
	TotalUses       *int32
	UsesPerCustomer *int32
	IsActive        *bool
	StartsAt        *time.Time
	EndsAt          *time.Time
}

// CreateExpenseInput is the admin payload for creating an expense.
type CreateExpenseInput struct {
	Date        string
	Category    string
	Amount      string
	Description string
}

// UpdateExpenseInput is the admin payload for updating an expense.
type UpdateExpenseInput struct {
	Date        *string
	Category    *string
	Amount      *string
	Description *string
}

// UpdateEmployeeInput is the admin payload for updating an employee.
type UpdateEmployeeInput struct {
	DisplayName *string
	Phone       *string
	Position    *string
	HireDate    *string
	IsActive    *bool
}

// UpdateCustomerProfileInput updates a customer's display name and phone.
type UpdateCustomerProfileInput struct {
	DisplayName *string
	Phone       *string
}

// ChatService owns private per-user chat storage.
type ChatService interface {
	CreateChat(ctx context.Context, title *string) (ChatView, error)
	ListChats(ctx context.Context, pageSize, pageOffset int32) ([]db.Chat, error)
	GetChat(ctx context.Context, chatID int64) (ChatView, error)
	AppendMessages(ctx context.Context, chatID int64, messages []ChatMessageInput) (ChatView, error)
	RenameChat(ctx context.Context, chatID int64, title string) (db.Chat, error)
	DeleteChat(ctx context.Context, chatID int64) error
}
