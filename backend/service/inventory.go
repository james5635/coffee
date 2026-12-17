package service

import (
	"context"
	"database/sql"
	"fmt"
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
	if err := s.requireManage(ctx); err != nil {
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
	if _, err := utils.ParseMoney(input.LowStockThreshold); err != nil {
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

// CreateRecipe links an ingredient quantity to a product.
func (s *inventoryService) CreateRecipe(ctx context.Context, productID, itemID int64, quantity string) error {
	if err := s.requireManage(ctx); err != nil {
		return err
	}
	if productID < 1 || itemID < 1 {
		return fmt.Errorf("%w: product and inventory item are required", ErrInvalidInput)
	}
	if !validQuantity(quantity) {
		return fmt.Errorf("%w: invalid recipe quantity", ErrInvalidInput)
	}
	return s.repository.CreateRecipe(ctx, db.CreateProductRecipeParams{
		ProductID: productID, InventoryItemID: itemID, Quantity: quantity,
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

func validStockReason(reason string) bool {
	switch reason {
	case "purchase", "sale", "waste", "correction", "return":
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

func nullStringPtr(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

// validQuantity accepts a non-negative decimal with at most three decimal
// places (the stock scale).
func validQuantity(value string) bool {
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
