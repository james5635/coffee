package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// CreateInventoryItemInput is the admin payload for a new ingredient.
type CreateInventoryItemInput struct {
	Name              string
	Unit              string
	LowStockThreshold string
	UnitCost          string
	SupplierID        *int64
}

type inventoryService struct {
	repository repository.InventoryRepository
}

func NewInventoryService(repo repository.InventoryRepository) InventoryService {
	return &inventoryService{repository: repo}
}

// CreateSupplier adds an active supplier.
func (s *inventoryService) CreateSupplier(ctx context.Context, name string, notes *string) (db.Supplier, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Supplier{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.Supplier{}, fmt.Errorf("%w: supplier name is required", ErrInvalidInput)
	}
	supplier, err := s.repository.CreateSupplier(ctx, db.CreateSupplierParams{
		Name: name, Notes: derefString(notes),
	})
	if err != nil {
		return db.Supplier{}, fmt.Errorf("create supplier: %w", err)
	}
	return supplier, nil
}

// SupplierByName returns a supplier by its unique name.
func (s *inventoryService) SupplierByName(ctx context.Context, name string) (db.Supplier, error) {
	supplier, err := s.repository.GetSupplierByName(ctx, name)
	return supplier, serviceRepositoryError(err)
}

// CreateItem adds an inventory item with zero opening quantity.
func (s *inventoryService) CreateItem(ctx context.Context, input CreateInventoryItemInput) (db.InventoryItem, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.InventoryItem{}, err
	}
	name := strings.TrimSpace(input.Name)
	unit := strings.TrimSpace(input.Unit)
	if name == "" || unit == "" {
		return db.InventoryItem{}, fmt.Errorf("%w: item name and unit are required", ErrInvalidInput)
	}
	if !validNonNegativeQuantity(input.LowStockThreshold) {
		return db.InventoryItem{}, fmt.Errorf("%w: invalid low stock threshold", ErrInvalidInput)
	}
	item, err := s.repository.CreateItem(ctx, db.CreateInventoryItemParams{
		Name: name, Unit: unit, LowStockThreshold: input.LowStockThreshold,
		SupplierID: nullInt64(input.SupplierID), UnitCost: nullStringPtr(input.UnitCost),
	})
	if err != nil {
		return db.InventoryItem{}, fmt.Errorf("create inventory item: %w", err)
	}
	return item, nil
}

// ItemByName returns an inventory item by its unique name.
func (s *inventoryService) ItemByName(ctx context.Context, name string) (db.InventoryItem, error) {
	item, err := s.repository.GetItemByName(ctx, name)
	return item, serviceRepositoryError(err)
}

// UpdateItem updates an ingredient. The unit is fixed at creation (BR-INV-07).
// Admin only.
func (s *inventoryService) UpdateItem(ctx context.Context, id int64, name, unitCost string, supplierID *int64, lowStockThreshold *string, isActive *bool) (db.InventoryItem, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.InventoryItem{}, err
	}
	if id < 1 {
		return db.InventoryItem{}, fmt.Errorf("%w: inventory item is required", ErrInvalidInput)
	}
	item, err := s.repository.GetItemByID(ctx, id)
	if err != nil {
		return db.InventoryItem{}, serviceRepositoryError(err)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = item.Name
	}
	if unitCost == "" {
		unitCost = item.UnitCost.String
	} else if !validUnitCost(unitCost) {
		return db.InventoryItem{}, fmt.Errorf("%w: invalid unit cost", ErrInvalidInput)
	}
	if lowStockThreshold != nil && *lowStockThreshold != "" && !validNonNegativeQuantity(*lowStockThreshold) {
		return db.InventoryItem{}, fmt.Errorf("%w: invalid low stock threshold", ErrInvalidInput)
	}
	threshold := item.LowStockThreshold
	if lowStockThreshold != nil && *lowStockThreshold != "" {
		threshold = *lowStockThreshold
	}
	var supID sql.NullInt64
	if supplierID != nil {
		supID = nullInt64(supplierID)
	} else {
		supID = item.SupplierID
	}
	active := item.IsActive
	if isActive != nil {
		active = *isActive
	}
	return s.repository.UpdateItem(ctx, db.UpdateInventoryItemParams{
		ID:                id,
		Name:              name,
		LowStockThreshold: threshold,
		UnitCost:          nullStringPtr(unitCost),
		SupplierID:        supID,
		IsActive:          active,
	})
}

// ListItems returns all inventory items. Admin only.
func (s *inventoryService) ListItems(ctx context.Context) ([]db.ListInventoryItemsRow, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListInventoryItems(ctx)
}

// LowStockItems returns items at or below their low-stock threshold (BR-INV-06). Admin only.
func (s *inventoryService) LowStockItems(ctx context.Context) ([]db.ListLowStockInventoryRow, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListLowStockInventory(ctx)
}

// StockMovements returns the movement history for an item (BR-INV-02). Admin only.
func (s *inventoryService) StockMovements(ctx context.Context, itemID int64, limit int32) ([]db.StockMovement, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	if itemID < 1 {
		return nil, fmt.Errorf("%w: inventory item is required", ErrInvalidInput)
	}
	if limit < 1 {
		limit = 50
	}
	return s.repository.ListStockMovements(ctx, itemID, limit)
}

// GetItem returns an inventory item by id. Admin only.
func (s *inventoryService) GetItem(ctx context.Context, id int64) (db.InventoryItem, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.InventoryItem{}, err
	}
	item, err := s.repository.GetItemByID(ctx, id)
	if err != nil {
		return db.InventoryItem{}, serviceRepositoryError(err)
	}
	return item, nil
}

// AddStock records a stock movement; the reason must be a known movement type.
func (s *inventoryService) AddStock(ctx context.Context, itemID int64, quantity, reason, note string) (db.AddStockMovementRow, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	if err := requirePermission(principal, "inventory.manage"); err != nil {
		return db.AddStockMovementRow{}, err
	}
	if itemID < 1 || !validStockReason(reason) {
		return db.AddStockMovementRow{}, fmt.Errorf("%w: invalid stock movement", ErrInvalidInput)
	}
	if !validQuantity(quantity) {
		return db.AddStockMovementRow{}, fmt.Errorf("%w: invalid stock quantity", ErrInvalidInput)
	}
	movement, err := s.repository.AddStockMovement(ctx, db.AddStockMovementParams{
		ID: itemID, Quantity: quantity, Reason: reason, Note: note,
		RecordedBy: nullInt64(&principal.UserID),
	})
	if err != nil {
		return db.AddStockMovementRow{}, fmt.Errorf("add stock movement: %w", err)
	}
	return movement, nil
}

// CreateRecipe links an ingredient quantity to a product, with yield and
// optional preparation instructions. All validation happens before the write so
// an invalid yield or instructions never leaves a partially-written recipe.
func (s *inventoryService) CreateRecipe(ctx context.Context, productID, itemID int64, quantity, yield_, preparationInstructions string) error {
	if err := s.requireManage(ctx); err != nil {
		return err
	}
	if productID < 1 || itemID < 1 {
		return fmt.Errorf("%w: product and inventory item are required", ErrInvalidInput)
	}
	if !validQuantity(quantity) {
		return fmt.Errorf("%w: invalid recipe quantity", ErrInvalidInput)
	}
	if qty, err := parseQuantity3(quantity); err != nil || qty <= 0 {
		return fmt.Errorf("%w: recipe quantity must be greater than zero", ErrInvalidInput)
	}
	if !validQuantity(yield_) {
		return fmt.Errorf("%w: invalid recipe yield", ErrInvalidInput)
	}
	yieldQty, err := utils.ParseMoney(yield_)
	if err != nil {
		return fmt.Errorf("%w: invalid recipe yield", ErrInvalidInput)
	}
	if yieldQty < 1 {
		return fmt.Errorf("%w: recipe yield must be >= 1", ErrInvalidInput)
	}
	return s.repository.CreateRecipe(ctx, db.CreateProductRecipeParams{
		ProductID:               productID,
		InventoryItemID:         itemID,
		Quantity:                quantity,
		Yield:                   yield_,
		PreparationInstructions: preparationInstructions,
	})
}

// StockMovementExists reports whether a movement with the given note was
// already recorded for an item (used to keep opening stock idempotent).
func (s *inventoryService) StockMovementExists(ctx context.Context, itemID int64, note string) (bool, error) {
	if err := s.requireManage(ctx); err != nil {
		return false, err
	}
	return s.repository.HasStockMovement(ctx, db.HasStockMovementParams{InventoryItemID: itemID, Note: note})
}

func (s *inventoryService) requireManage(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	return requirePermission(principal, "inventory.manage")
}

func requireAdmin(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if !principal.HasRole("admin") {
		return fmt.Errorf("%w: admin role required", ErrForbidden)
	}
	return nil
}

// UpdateRecipe updates a recipe line's quantity, yield, and instructions.
// Yield must be >= 1 (BR-RCP-02). Admin only.
func (s *inventoryService) UpdateRecipe(ctx context.Context, productID, itemID int64, quantity, yield_, preparationInstructions string) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if productID < 1 || itemID < 1 {
		return fmt.Errorf("%w: product and inventory item are required", ErrInvalidInput)
	}
	if !validQuantity(quantity) {
		return fmt.Errorf("%w: invalid recipe quantity", ErrInvalidInput)
	}
	if qty, err := parseQuantity3(quantity); err != nil || qty <= 0 {
		return fmt.Errorf("%w: recipe quantity must be greater than zero", ErrInvalidInput)
	}
	if !validQuantity(yield_) {
		return fmt.Errorf("%w: invalid recipe yield", ErrInvalidInput)
	}
	yieldQty, err := utils.ParseMoney(yield_)
	if err != nil {
		return fmt.Errorf("%w: invalid recipe yield", ErrInvalidInput)
	}
	if yieldQty < 1 {
		return fmt.Errorf("%w: recipe yield must be >= 1", ErrInvalidInput)
	}
	return s.repository.UpdateProductRecipe(ctx, db.UpdateProductRecipeParams{
		ProductID:               productID,
		InventoryItemID:         itemID,
		Quantity:                quantity,
		Yield:                   yield_,
		PreparationInstructions: preparationInstructions,
	})
}

// DeleteRecipe removes a recipe line. Admin only.
func (s *inventoryService) DeleteRecipe(ctx context.Context, productID, itemID int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	return s.repository.DeleteProductRecipe(ctx, productID, itemID)
}

// ListRecipes returns the recipe lines for a product. Visible to barista,
// cashier, and admin (BR-PREP-06); never to customer.
func (s *inventoryService) ListRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if !principal.HasPermission("inventory.read") && !principal.HasPermission("order.read.preparation_queue") {
		return nil, fmt.Errorf("%w: missing inventory.read or order.read.preparation_queue", ErrForbidden)
	}
	return s.repository.ListProductRecipes(ctx, productID)
}

// UpdateSupplier updates a supplier. Admin only (BR-PUR-05).
func (s *inventoryService) UpdateSupplier(ctx context.Context, id int64, name, contactName, email, phone, notes string, isActive bool) (db.Supplier, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Supplier{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.Supplier{}, fmt.Errorf("%w: supplier name is required", ErrInvalidInput)
	}
	return s.repository.UpdateSupplier(ctx, db.UpdateSupplierParams{
		ID:          id,
		Name:        name,
		ContactName: nullStringPtr(contactName),
		Email:       nullStringPtr(email),
		Phone:       nullStringPtr(phone),
		Notes:       notes,
		IsActive:    isActive,
	})
}

// SetSupplierActive activates or deactivates a supplier. Admin only.
func (s *inventoryService) SetSupplierActive(ctx context.Context, id int64, active bool) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	supplier, err := s.repository.GetSupplierByID(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	_, err = s.repository.UpdateSupplier(ctx, db.UpdateSupplierParams{
		ID:          supplier.ID,
		Name:        supplier.Name,
		ContactName: nullStringPtr(derefNullString(supplier.ContactName)),
		Email:       nullStringPtr(derefNullString(supplier.Email)),
		Phone:       nullStringPtr(derefNullString(supplier.Phone)),
		Notes:       supplier.Notes,
		IsActive:    active,
	})
	return err
}

// derefNullString returns the string value of a sql.NullString, or "" if invalid.
func derefNullString(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

// ListSuppliers returns all suppliers (including inactive) for admin.
func (s *inventoryService) ListSuppliers(ctx context.Context) ([]db.Supplier, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListAllSuppliers(ctx)
}

// GetSupplier returns a supplier by id. Admin only.
func (s *inventoryService) GetSupplier(ctx context.Context, id int64) (db.Supplier, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Supplier{}, err
	}
	supplier, err := s.repository.GetSupplierByID(ctx, id)
	if err != nil {
		return db.Supplier{}, serviceRepositoryError(err)
	}
	return supplier, nil
}

// AdjustStock records a manual stock adjustment. Requires a reason and admin role (BR-INV-04).
func (s *inventoryService) AdjustStock(ctx context.Context, itemID int64, quantity, reason, note string) (db.AddStockMovementRow, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.AddStockMovementRow{}, err
	}
	if itemID < 1 || reason != "adjustment" {
		return db.AddStockMovementRow{}, fmt.Errorf("%w: invalid stock adjustment", ErrInvalidInput)
	}
	if !validQuantity(quantity) {
		return db.AddStockMovementRow{}, fmt.Errorf("%w: invalid stock quantity", ErrInvalidInput)
	}
	note = strings.TrimSpace(note)
	if note == "" {
		return db.AddStockMovementRow{}, fmt.Errorf("%w: adjustment reason is required", ErrInvalidInput)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	return s.repository.AdjustStockWithAudit(ctx, db.AddStockMovementParams{
		ID: itemID, Quantity: quantity, Reason: reason, Note: note,
		RecordedBy: nullInt64(&principal.UserID),
	}, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "stock_adjustment", Entity: "inventory_item",
		EntityID: nullInt64(&itemID), AfterSummary: fmt.Sprintf("quantity=%s reason=%s note=%s", quantity, reason, note),
	})
}

// CreatePurchaseOrder creates a DRAFT purchase order. Admin only.
func (s *inventoryService) CreatePurchaseOrder(ctx context.Context, supplierID int64, notes string, createdBy int64) (db.PurchaseOrder, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.PurchaseOrder{}, err
	}
	if supplierID < 1 {
		return db.PurchaseOrder{}, fmt.Errorf("%w: supplier is required", ErrInvalidInput)
	}
	// BR-PUR-01: the supplier must exist and be active.
	supplier, err := s.repository.GetSupplierByID(ctx, supplierID)
	if err != nil {
		return db.PurchaseOrder{}, serviceRepositoryError(err)
	}
	if !supplier.IsActive {
		return db.PurchaseOrder{}, fmt.Errorf("%w: supplier is inactive", ErrInvalidInput)
	}
	return s.repository.CreatePurchaseOrder(ctx, db.CreatePurchaseOrderParams{
		SupplierID: supplierID, Notes: notes, CreatedBy: nullInt64(&createdBy),
	})
}

// GetPurchaseOrder returns a purchase order. Admin only.
func (s *inventoryService) GetPurchaseOrder(ctx context.Context, id int64) (db.PurchaseOrder, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.PurchaseOrder{}, err
	}
	return s.repository.GetPurchaseOrder(ctx, id)
}

// GetPurchaseOrderLine returns a purchase order line. Admin only.
func (s *inventoryService) GetPurchaseOrderLine(ctx context.Context, id int64) (db.PurchaseOrderLine, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.PurchaseOrderLine{}, err
	}
	return s.repository.GetPurchaseOrderLine(ctx, id)
}

// ListPurchaseOrderLines returns the lines of a purchase order. Admin only.
func (s *inventoryService) ListPurchaseOrderLines(ctx context.Context, orderID int64) ([]db.PurchaseOrderLine, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListPurchaseOrderLines(ctx, orderID)
}

// ListPurchaseOrders returns a page of purchase orders. Admin only.
func (s *inventoryService) ListPurchaseOrders(ctx context.Context, pageSize, pageOffset int32) ([]db.PurchaseOrder, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	pageSize, pageOffset = clampPage(pageSize, pageOffset)
	return s.repository.ListPurchaseOrders(ctx, pageSize, pageOffset)
}

// UpdatePurchaseOrder updates a DRAFT purchase order's supplier/notes.
// Omitted (nil) fields keep their current values. Admin only.
func (s *inventoryService) UpdatePurchaseOrder(ctx context.Context, id int64, supplierID *int64, notes *string) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if order.Status != OrderDraft {
		return fmt.Errorf("%w: only a DRAFT purchase order can be edited", ErrInvalidState)
	}
	effectiveSupplierID := order.SupplierID
	if supplierID != nil {
		if *supplierID < 1 {
			return fmt.Errorf("%w: supplier is required", ErrInvalidInput)
		}
		effectiveSupplierID = *supplierID
	}
	// BR-PUR-01: the supplier must exist and be active.
	supplier, err := s.repository.GetSupplierByID(ctx, effectiveSupplierID)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if !supplier.IsActive {
		return fmt.Errorf("%w: supplier is inactive", ErrInvalidInput)
	}
	effectiveNotes := order.Notes
	if notes != nil {
		effectiveNotes = *notes
	}
	return s.repository.UpdatePurchaseOrder(ctx, db.UpdatePurchaseOrderParams{
		ID: id, SupplierID: effectiveSupplierID, Notes: effectiveNotes,
	})
}

// OrderPurchaseOrder moves a DRAFT purchase order to ORDERED. Requires at least one line. Admin only.
func (s *inventoryService) OrderPurchaseOrder(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if order.Status != OrderDraft {
		return fmt.Errorf("%w: only a DRAFT purchase order can be ordered", ErrInvalidState)
	}
	lines, err := s.repository.ListPurchaseOrderLines(ctx, id)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return fmt.Errorf("%w: a purchase order requires at least one line", ErrInvalidInput)
	}
	return s.repository.UpdatePurchaseOrderStatus(ctx, id, OrderOrdered)
}

// CancelPurchaseOrder cancels a DRAFT or ORDERED purchase order. Admin only.
func (s *inventoryService) CancelPurchaseOrder(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if order.Status != OrderDraft && order.Status != OrderOrdered {
		return fmt.Errorf("%w: only DRAFT or ORDERED purchase orders can be cancelled", ErrInvalidState)
	}
	return s.repository.UpdatePurchaseOrderStatus(ctx, id, OrderCancelled)
}

// CreatePurchaseOrderLine adds a line to a DRAFT purchase order. Admin only.
func (s *inventoryService) CreatePurchaseOrderLine(ctx context.Context, orderID, itemID int64, quantity, unitCost string) (db.PurchaseOrderLine, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.PurchaseOrderLine{}, err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, orderID)
	if err != nil {
		return db.PurchaseOrderLine{}, serviceRepositoryError(err)
	}
	if order.Status != OrderDraft {
		return db.PurchaseOrderLine{}, fmt.Errorf("%w: only a DRAFT purchase order can be edited", ErrInvalidState)
	}
	if !validQuantity(quantity) {
		return db.PurchaseOrderLine{}, fmt.Errorf("%w: invalid quantity", ErrInvalidInput)
	}
	if !validUnitCost(unitCost) {
		return db.PurchaseOrderLine{}, fmt.Errorf("%w: invalid unit cost", ErrInvalidInput)
	}
	return s.repository.CreatePurchaseOrderLine(ctx, db.CreatePurchaseOrderLineParams{
		PurchaseOrderID: orderID, InventoryItemID: itemID, Quantity: quantity, UnitCost: unitCost,
	})
}

// UpdatePurchaseOrderLine updates a line on a DRAFT purchase order.
// Omitted (nil) fields keep their current values. Admin only.
func (s *inventoryService) UpdatePurchaseOrderLine(ctx context.Context, orderID, lineID int64, quantity, unitCost *string) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, orderID)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if order.Status != OrderDraft {
		return fmt.Errorf("%w: only a DRAFT purchase order can be edited", ErrInvalidState)
	}
	line, err := s.repository.GetPurchaseOrderLine(ctx, lineID)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if line.PurchaseOrderID != orderID {
		return fmt.Errorf("%w: purchase order line not found", ErrNotFound)
	}
	effectiveQuantity := line.Quantity
	if quantity != nil {
		effectiveQuantity = *quantity
	}
	if !validQuantity(effectiveQuantity) {
		return fmt.Errorf("%w: invalid quantity", ErrInvalidInput)
	}
	effectiveUnitCost := line.UnitCost
	if unitCost != nil {
		effectiveUnitCost = *unitCost
	}
	if !validUnitCost(effectiveUnitCost) {
		return fmt.Errorf("%w: invalid unit cost", ErrInvalidInput)
	}
	return s.repository.UpdatePurchaseOrderLine(ctx, db.UpdatePurchaseOrderLineParams{
		ID: lineID, Quantity: effectiveQuantity, UnitCost: effectiveUnitCost, PurchaseOrderID: orderID,
	})
}

// DeletePurchaseOrderLine removes a line from a DRAFT purchase order. Admin only.
func (s *inventoryService) DeletePurchaseOrderLine(ctx context.Context, orderID, lineID int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	order, err := s.repository.GetPurchaseOrder(ctx, orderID)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if order.Status != OrderDraft {
		return fmt.Errorf("%w: only a DRAFT purchase order can be edited", ErrInvalidState)
	}
	return s.repository.DeletePurchaseOrderLine(ctx, db.DeletePurchaseOrderLineParams{ID: lineID, PurchaseOrderID: orderID})
}

// ReceivePurchaseOrder records received quantities, adds stock movements exactly
// once, refreshes ingredient costs, and moves the order to RECEIVED when fully
// received. Everything runs in one transaction (BR-GEN-06). Admin only.
func (s *inventoryService) ReceivePurchaseOrder(ctx context.Context, id int64, receipts []PurchaseOrderLineReceipt) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if len(receipts) == 0 {
		return fmt.Errorf("%w: at least one line receipt is required", ErrInvalidInput)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	return s.repository.WithinReceivingTx(ctx, func(tx repository.ReceivingTx) error {
		// Lock the order and its lines first: concurrent receipts then
		// serialize on the FOR UPDATE locks instead of both computing a
		// delta from the same previous received_quantity.
		order, err := tx.GetPurchaseOrderForUpdate(ctx, id)
		if err != nil {
			return serviceRepositoryError(err)
		}
		if order.Status != OrderOrdered {
			return fmt.Errorf("%w: only an ORDERED purchase order can be received", ErrInvalidState)
		}
		lines, err := tx.ListPurchaseOrderLinesForUpdate(ctx, id)
		if err != nil {
			return err
		}
		lineByID := make(map[int64]db.PurchaseOrderLine, len(lines))
		for _, line := range lines {
			lineByID[line.ID] = line
		}
		seen := make(map[int64]bool, len(receipts))
		for _, receipt := range receipts {
			if seen[receipt.LineID] {
				return fmt.Errorf("%w: duplicate receipt for line %d", ErrInvalidInput, receipt.LineID)
			}
			seen[receipt.LineID] = true
			line, ok := lineByID[receipt.LineID]
			if !ok {
				return fmt.Errorf("%w: purchase order line %d not found", ErrInvalidInput, receipt.LineID)
			}
			received, err := parseQuantity3(receipt.ReceivedQuantity)
			if err != nil {
				return fmt.Errorf("%w: invalid received quantity", ErrInvalidInput)
			}
			if received.Cmp(quantity3(0)) < 0 {
				return fmt.Errorf("%w: received quantity cannot be negative", ErrInvalidInput)
			}
			current, err := parseQuantity3(line.ReceivedQuantity)
			if err != nil {
				return fmt.Errorf("parse received quantity: %w", err)
			}
			if received.Cmp(current) < 0 {
				return fmt.Errorf("%w: received quantity cannot be reduced", ErrInvalidInput)
			}
			ordered, err := parseQuantity3(line.Quantity)
			if err != nil {
				return fmt.Errorf("parse ordered quantity: %w", err)
			}
			if received.Cmp(ordered) > 0 {
				return fmt.Errorf("%w: line %d cannot be over-received", ErrInvalidInput, receipt.LineID)
			}
			delta := received.Sub(current)
			if delta.Cmp(quantity3(0)) > 0 {
				// Add stock exactly once: only the newly received amount (BR-INV-05).
				note := fmt.Sprintf("Purchase order #%d receipt", order.ID)
				if _, err := tx.AddStockMovement(ctx, db.AddStockMovementParams{
					ID: line.InventoryItemID, Quantity: delta.String(),
					Reason: "purchase", Note: note, RecordedBy: nullInt64(&principal.UserID),
				}); err != nil {
					return fmt.Errorf("receive stock: %w", err)
				}
				// BR-PUR-04: the receipt refreshes the ingredient's unit cost.
				item, err := tx.GetInventoryItemByID(ctx, line.InventoryItemID)
				if err != nil {
					return fmt.Errorf("load ingredient: %w", err)
				}
				if _, err := tx.UpdateInventoryItem(ctx, db.UpdateInventoryItemParams{
					ID: item.ID, Name: item.Name, LowStockThreshold: item.LowStockThreshold,
					UnitCost:   sql.NullString{String: line.UnitCost, Valid: true},
					SupplierID: item.SupplierID, IsActive: item.IsActive,
				}); err != nil {
					return fmt.Errorf("update ingredient cost: %w", err)
				}
			}
			if err := tx.ReceivePurchaseOrderLine(ctx, db.ReceivePurchaseOrderLineParams{
				ID: receipt.LineID, PurchaseOrderID: id, ReceivedQuantity: receipt.ReceivedQuantity,
			}); err != nil {
				return fmt.Errorf("record receipt: %w", err)
			}
		}

		// Re-check whether all lines are now fully received.
		lines, err = tx.ListPurchaseOrderLinesForUpdate(ctx, id)
		if err != nil {
			return err
		}
		allReceived := len(lines) > 0
		for _, line := range lines {
			q, err := parseQuantity3(line.Quantity)
			if err != nil {
				return err
			}
			received, err := parseQuantity3(line.ReceivedQuantity)
			if err != nil {
				return err
			}
			if received.Cmp(q) < 0 {
				allReceived = false
				break
			}
		}
		if allReceived {
			return tx.UpdatePurchaseOrderStatus(ctx, db.UpdatePurchaseOrderStatusParams{ID: id, Status: OrderReceived})
		}
		return nil
	})
}

// quantity3 is a stock quantity expressed in thousandths of the base unit
// (BR-INV-01: at most three decimal places).
type quantity3 int64

func parseQuantity3(value string) (quantity3, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("empty quantity")
	}
	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = value[1:]
	} else if strings.HasPrefix(value, "+") {
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, fmt.Errorf("invalid quantity %q", value)
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid quantity %q", value)
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
		if len(frac) > 3 {
			return 0, fmt.Errorf("quantity %q has more than three decimal places", value)
		}
		for _, r := range frac {
			if r < '0' || r > '9' {
				return 0, fmt.Errorf("invalid quantity %q", value)
			}
		}
	}
	frac += strings.Repeat("0", 3-len(frac))
	n, err := strconv.ParseInt(parts[0]+frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quantity %q", value)
	}
	if negative {
		n = -n
	}
	return quantity3(n), nil
}

func (q quantity3) String() string {
	negative := q < 0
	if negative {
		q = -q
	}
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%03d", sign, q/1000, q%1000)
}

func (q quantity3) Cmp(other quantity3) int {
	if q < other {
		return -1
	}
	if q > other {
		return 1
	}
	return 0
}

func (q quantity3) Add(other quantity3) quantity3 { return q + other }

func (q quantity3) Sub(other quantity3) quantity3 { return q - other }

func (q quantity3) Negate() quantity3 { return -q }

// consumptionThousandths computes (lineQty / yieldQty) × itemQty, rounded
// half-up to thousandths (BR-RCP-02: consumption per item = line quantity ÷ yield).
func consumptionThousandths(lineQty, yieldQty quantity3, itemQty int64) quantity3 {
	// lineQty and yieldQty are in thousandths. Actual g per batch = lineQty/1000,
	// yield (cups) per batch = yieldQty/1000, so g per cup = lineQty/yieldQty.
	// Total g for itemQty cups = (lineQty/yieldQty) × itemQty; total thousandths = × 1000.
	rat := new(big.Rat).SetInt64(int64(lineQty))
	rat.Quo(rat, new(big.Rat).SetInt64(int64(yieldQty)))
	rat.Mul(rat, new(big.Rat).SetInt64(itemQty))
	rat.Mul(rat, big.NewRat(1000, 1))
	num := rat.Num()
	den := rat.Denom()
	half := new(big.Int).Quo(den, big.NewInt(2))
	rounded := new(big.Int).Add(num, half)
	rounded.Quo(rounded, den)
	return quantity3(rounded.Int64())
}

// ConsumeRecipeStock consumes recipe ingredients for a completed order within
// the same transaction. Rejected if any ingredient is insufficient (BR-INV-03).
func (s *inventoryService) ConsumeRecipeStock(ctx context.Context, tx repository.OrderTx, orderID int64, orderNumber string, recordedBy int64, items []db.OrderItem) error {
	consumed := make(map[int64]quantity3)
	for _, item := range items {
		if !item.ProductID.Valid || item.ProductID.Int64 < 1 {
			continue
		}
		recipes, err := tx.ListProductRecipes(ctx, item.ProductID.Int64)
		if err != nil {
			return fmt.Errorf("list recipes for product %d: %w", item.ProductID.Int64, err)
		}
		for _, recipe := range recipes {
			lineQty, err := parseQuantity3(recipe.Quantity)
			if err != nil {
				return fmt.Errorf("parse recipe quantity: %w", err)
			}
			yieldQty, err := parseQuantity3(recipe.Yield)
			if err != nil || yieldQty == 0 {
				return fmt.Errorf("invalid recipe yield for product %d", item.ProductID.Int64)
			}
			total := consumptionThousandths(lineQty, yieldQty, int64(item.Quantity))
			consumed[recipe.InventoryItemID] += total
		}
	}

	for itemID, total := range consumed {
		item, err := tx.GetItemByID(ctx, itemID)
		if err != nil {
			return fmt.Errorf("load inventory item %d: %w", itemID, err)
		}
		current, err := parseQuantity3(item.Quantity)
		if err != nil {
			return fmt.Errorf("parse stock for item %d: %w", itemID, err)
		}
		if current.Cmp(total) < 0 {
			return fmt.Errorf("%w: insufficient stock for inventory item %d (%s)", ErrInsufficient, itemID, item.Name)
		}
		note := fmt.Sprintf("Order #%s completion", orderNumber)
		if _, err := tx.AddStockMovement(ctx, db.AddStockMovementParams{
			ID: itemID, Quantity: total.Negate().String(), Reason: "sale", Note: note,
			RecordedBy: sql.NullInt64{Int64: recordedBy, Valid: true},
		}); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: insufficient stock for inventory item %d", ErrInsufficient, itemID)
			}
			return fmt.Errorf("consume stock for item %d: %w", itemID, err)
		}
	}
	return nil
}

func validStockReason(reason string) bool {
	switch reason {
	case "purchase", "sale", "waste", "adjustment", "return", "correction":
		return true
	default:
		return false
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Purchase order statuses (BR-PUR-02).
const (
	OrderDraft    = "draft"
	OrderOrdered  = "ordered"
	OrderReceived = "received"
)

func nullStringPtr(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

// validUnitCost accepts a non-negative decimal with at most four decimal
// places (the purchase unit cost scale).
func validUnitCost(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return false
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return false
		}
	}
	if len(parts) == 2 {
		if len(parts[1]) > 4 {
			return false
		}
		for _, r := range parts[1] {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

// validNonNegativeQuantity accepts a non-negative decimal with at most three
// decimal places (BR-INV-01).
func validNonNegativeQuantity(value string) bool {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "+") {
		return false
	}
	return validQuantity(trimmed)
}

// validQuantity accepts a decimal with at most three decimal places (the stock
// quantity scale). A leading sign is allowed for movement deltas; non-negative
// fields use validNonNegativeQuantity.
func validQuantity(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return false
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return false
		}
	}
	if len(parts) == 2 {
		if len(parts[1]) > 3 {
			return false
		}
		for _, r := range parts[1] {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}
