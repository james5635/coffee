package repository

import (
	"context"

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
