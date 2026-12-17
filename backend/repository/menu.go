package repository

import (
	"context"
	"database/sql"

	"github.com/james5635/coffee/backend/db"
)

var _ MenuRepository = (*Postgres)(nil)

func (p *Postgres) ListCategories(ctx context.Context) ([]db.Category, error) {
	return p.queries.ListActiveCategories(ctx)
}

func (p *Postgres) ListProducts(ctx context.Context, categoryID *int64) ([]db.Product, error) {
	rows, err := p.queries.ListAvailableProducts(ctx)
	if err != nil {
		return nil, err
	}
	products := make([]db.Product, 0, len(rows))
	for _, row := range rows {
		if categoryID != nil && (!row.CategoryID.Valid || row.CategoryID.Int64 != *categoryID) {
			continue
		}
		products = append(products, db.Product{
			ID: row.ID, CategoryID: row.CategoryID, Name: row.Name,
			Description: row.Description, Price: row.Price, Sku: row.Sku,
			ImageUrl: row.ImageUrl, IsAvailable: row.IsAvailable,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return products, nil
}

func (p *Postgres) GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error) {
	row, err := p.queries.GetSellableProduct(ctx, productID)
	if err != nil {
		return db.GetSellableProductRow{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error) {
	return p.queries.ListProductModifierGroups(ctx, productID)
}

func (p *Postgres) CreateCategory(ctx context.Context, params db.CreateCategoryParams) (db.Category, error) {
	return p.queries.CreateCategory(ctx, params)
}

func (p *Postgres) GetCategoryByName(ctx context.Context, name string) (db.Category, error) {
	row, err := p.queries.GetCategoryByName(ctx, name)
	if err != nil {
		return db.Category{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) CreateProduct(ctx context.Context, params db.CreateProductParams) (db.CreateProductRow, error) {
	return p.queries.CreateProduct(ctx, params)
}

func (p *Postgres) GetProductBySku(ctx context.Context, sku string) (db.Product, error) {
	row, err := p.queries.GetProductBySku(ctx, sql.NullString{String: sku, Valid: true})
	if err != nil {
		return db.Product{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error) {
	row, err := p.queries.GetModifierGroupByName(ctx, name)
	if err != nil {
		return db.ModifierGroup{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) CreateModifierGroup(ctx context.Context, params db.CreateModifierGroupParams) (db.ModifierGroup, error) {
	return p.queries.CreateModifierGroup(ctx, params)
}

func (p *Postgres) CreateModifier(ctx context.Context, params db.CreateModifierParams) (db.Modifier, error) {
	return p.queries.CreateModifier(ctx, params)
}

func (p *Postgres) AttachModifierGroup(ctx context.Context, params db.AttachModifierGroupParams) error {
	return p.queries.AttachModifierGroup(ctx, params)
}

func (p *Postgres) SetProductImage(ctx context.Context, params db.SetProductImageParams) error {
	return p.queries.SetProductImage(ctx, params)
}
