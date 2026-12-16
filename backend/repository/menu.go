package repository

import (
	"context"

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
