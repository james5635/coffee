package repository

import (
	"context"
	"fmt"

	"github.com/james5635/coffee/backend/db"
)

var _ InventoryRepository = (*Postgres)(nil)

func (p *Postgres) CreateSupplier(ctx context.Context, params db.CreateSupplierParams) (db.Supplier, error) {
	return p.queries.CreateSupplier(ctx, params)
}

func (p *Postgres) GetSupplierByName(ctx context.Context, name string) (db.Supplier, error) {
	row, err := p.queries.GetSupplierByName(ctx, name)
	if err != nil {
		return db.Supplier{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) CreateItem(ctx context.Context, params db.CreateInventoryItemParams) (db.InventoryItem, error) {
	return p.queries.CreateInventoryItem(ctx, params)
}

func (p *Postgres) GetItemByName(ctx context.Context, name string) (db.InventoryItem, error) {
	row, err := p.queries.GetInventoryItemByName(ctx, name)
	if err != nil {
		return db.InventoryItem{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	row, err := p.queries.GetInventoryItemByID(ctx, id)
	if err != nil {
		return db.InventoryItem{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) UpdateItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error) {
	row, err := p.queries.UpdateInventoryItem(ctx, params)
	if err != nil {
		return db.InventoryItem{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	row, err := p.queries.AddStockMovement(ctx, params)
	if err != nil {
		return db.AddStockMovementRow{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) HasStockMovement(ctx context.Context, params db.HasStockMovementParams) (bool, error) {
	return p.queries.HasStockMovement(ctx, params)
}

func (p *Postgres) CreateRecipe(ctx context.Context, params db.CreateProductRecipeParams) error {
	return p.queries.CreateProductRecipe(ctx, params)
}

func (p *Postgres) ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	return p.queries.ListProductRecipes(ctx, productID)
}

func (p *Postgres) UpdateProductRecipe(ctx context.Context, params db.UpdateProductRecipeParams) error {
	return p.queries.UpdateProductRecipe(ctx, params)
}

func (p *Postgres) DeleteProductRecipe(ctx context.Context, productID, inventoryItemID int64) error {
	return p.queries.DeleteProductRecipe(ctx, db.DeleteProductRecipeParams{ProductID: productID, InventoryItemID: inventoryItemID})
}

func (p *Postgres) GetSupplierByID(ctx context.Context, id int64) (db.Supplier, error) {
	row, err := p.queries.GetSupplierByID(ctx, id)
	if err != nil {
		return db.Supplier{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) UpdateSupplier(ctx context.Context, params db.UpdateSupplierParams) (db.Supplier, error) {
	row, err := p.queries.UpdateSupplier(ctx, params)
	if err != nil {
		return db.Supplier{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListAllSuppliers(ctx context.Context) ([]db.Supplier, error) {
	return p.queries.ListAllSuppliers(ctx)
}

func (p *Postgres) ListInventoryItems(ctx context.Context) ([]db.ListInventoryItemsRow, error) {
	return p.queries.ListInventoryItems(ctx)
}

func (p *Postgres) ListLowStockInventory(ctx context.Context) ([]db.ListLowStockInventoryRow, error) {
	return p.queries.ListLowStockInventory(ctx)
}

func (p *Postgres) ListStockMovements(ctx context.Context, itemID int64, limit int32) ([]db.StockMovement, error) {
	return p.queries.ListStockMovements(ctx, db.ListStockMovementsParams{InventoryItemID: itemID, Limit: limit})
}

func (p *Postgres) CreatePurchaseOrder(ctx context.Context, params db.CreatePurchaseOrderParams) (db.PurchaseOrder, error) {
	row, err := p.queries.CreatePurchaseOrder(ctx, params)
	if err != nil {
		return db.PurchaseOrder{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetPurchaseOrder(ctx context.Context, id int64) (db.PurchaseOrder, error) {
	row, err := p.queries.GetPurchaseOrder(ctx, id)
	if err != nil {
		return db.PurchaseOrder{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListPurchaseOrders(ctx context.Context, limit, offset int32) ([]db.PurchaseOrder, error) {
	return p.queries.ListPurchaseOrders(ctx, db.ListPurchaseOrdersParams{Limit: limit, Offset: offset})
}

func (p *Postgres) UpdatePurchaseOrder(ctx context.Context, params db.UpdatePurchaseOrderParams) error {
	return p.queries.UpdatePurchaseOrder(ctx, params)
}

func (p *Postgres) UpdatePurchaseOrderStatus(ctx context.Context, id int64, status string) error {
	return p.queries.UpdatePurchaseOrderStatus(ctx, db.UpdatePurchaseOrderStatusParams{ID: id, Status: status})
}

func (p *Postgres) CreatePurchaseOrderLine(ctx context.Context, params db.CreatePurchaseOrderLineParams) (db.PurchaseOrderLine, error) {
	row, err := p.queries.CreatePurchaseOrderLine(ctx, params)
	if err != nil {
		return db.PurchaseOrderLine{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetPurchaseOrderLine(ctx context.Context, id int64) (db.PurchaseOrderLine, error) {
	row, err := p.queries.GetPurchaseOrderLine(ctx, id)
	if err != nil {
		return db.PurchaseOrderLine{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListPurchaseOrderLines(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error) {
	return p.queries.ListPurchaseOrderLines(ctx, purchaseOrderID)
}

func (p *Postgres) UpdatePurchaseOrderLine(ctx context.Context, params db.UpdatePurchaseOrderLineParams) error {
	return p.queries.UpdatePurchaseOrderLine(ctx, params)
}

func (p *Postgres) DeletePurchaseOrderLine(ctx context.Context, params db.DeletePurchaseOrderLineParams) error {
	return p.queries.DeletePurchaseOrderLine(ctx, params)
}

func (p *Postgres) ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error {
	return p.queries.ReceivePurchaseOrderLine(ctx, params)
}

// AdjustStockWithAudit records a manual stock adjustment and its audit entry in
// one transaction (BR-AUD-01).
func (p *Postgres) AdjustStockWithAudit(ctx context.Context, params db.AddStockMovementParams, audit db.CreateAuditLogParams) (db.AddStockMovementRow, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return db.AddStockMovementRow{}, fmt.Errorf("begin adjustment transaction: %w", err)
	}
	defer tx.Rollback()
	qtx := p.queries.WithTx(tx)
	movement, err := qtx.AddStockMovement(ctx, params)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	if _, err := qtx.CreateAuditLog(ctx, audit); err != nil {
		return db.AddStockMovementRow{}, fmt.Errorf("record audit log: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return db.AddStockMovementRow{}, fmt.Errorf("commit adjustment: %w", err)
	}
	return movement, nil
}
