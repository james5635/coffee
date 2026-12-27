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

func (p *Postgres) CreateProduct(ctx context.Context, params db.CreateProductParams) (db.Product, error) {
	return p.queries.CreateProduct(ctx, params)
}

func (p *Postgres) GetProductBySku(ctx context.Context, sku string) (db.Product, error) {
	row, err := p.queries.GetProductBySku(ctx, sql.NullString{String: sku, Valid: true})
	if err != nil {
		return db.Product{}, mapQueryError(err)
	}
	return db.Product{
		ID:          row.ID,
		CategoryID:  row.CategoryID,
		Name:        row.Name,
		Description: row.Description,
		Price:       row.Price,
		Sku:         row.Sku,
		IsAvailable: row.IsAvailable,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		ImageUrl:    row.ImageUrl,
	}, nil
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

func (p *Postgres) GetProductByID(ctx context.Context, productID int64) (db.Product, error) {
	row, err := p.queries.GetProductByID(ctx, productID)
	if err != nil {
		return db.Product{}, mapQueryError(err)
	}
	return db.Product{
		ID:          row.ID,
		CategoryID:  row.CategoryID,
		Name:        row.Name,
		Description: row.Description,
		Price:       row.Price,
		Sku:         row.Sku,
		IsAvailable: row.IsAvailable,
		ImageUrl:    row.ImageUrl,
		IsArchived:  row.IsArchived,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func (p *Postgres) UpdateCategory(ctx context.Context, params db.UpdateCategoryParams) (db.Category, error) {
	row, err := p.queries.UpdateCategory(ctx, params)
	if err != nil {
		return db.Category{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) UpdateProduct(ctx context.Context, params db.UpdateProductParams) (db.Product, error) {
	row, err := p.queries.UpdateProduct(ctx, params)
	if err != nil {
		return db.Product{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ArchiveProduct(ctx context.Context, productID int64) error {
	rowsAffected, err := p.queries.ArchiveProduct(ctx, productID)
	if err != nil {
		return mapQueryError(err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) RestoreProduct(ctx context.Context, productID int64) error {
	rowsAffected, err := p.queries.RestoreProduct(ctx, productID)
	if err != nil {
		return mapQueryError(err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) UpdateModifierGroup(ctx context.Context, params db.UpdateModifierGroupParams) (db.ModifierGroup, error) {
	row, err := p.queries.UpdateModifierGroup(ctx, params)
	if err != nil {
		return db.ModifierGroup{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) UpdateModifier(ctx context.Context, params db.UpdateModifierParams) (db.Modifier, error) {
	row, err := p.queries.UpdateModifier(ctx, params)
	if err != nil {
		return db.Modifier{}, mapQueryError(err)
	}
	return row, nil
}

// UpdateModifierWithAudit updates a modifier and writes its audit entry
// atomically (BR-AUD-01).
func (p *Postgres) UpdateModifierWithAudit(ctx context.Context, params db.UpdateModifierParams, audit db.CreateAuditLogParams) (db.Modifier, error) {
	var modifier db.Modifier
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		modifier, err = q.UpdateModifier(ctx, params)
		if err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: modifier.ID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return modifier, err
}

func (p *Postgres) GetModifierByID(ctx context.Context, id int64) (db.Modifier, error) {
	row, err := p.queries.GetModifierByID(ctx, id)
	if err != nil {
		return db.Modifier{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) DetachModifierGroup(ctx context.Context, params db.DetachModifierGroupParams) error {
	return p.queries.DetachModifierGroup(ctx, params)
}

func (p *Postgres) ListAllCategories(ctx context.Context) ([]db.Category, error) {
	return p.queries.ListAllCategories(ctx)
}

func (p *Postgres) ArchiveCategory(ctx context.Context, id int64) error {
	rows, err := p.queries.ArchiveCategory(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) RestoreCategory(ctx context.Context, id int64) error {
	rows, err := p.queries.RestoreCategory(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) ListStaffProducts(ctx context.Context) ([]db.Product, error) {
	return p.queries.ListStaffProducts(ctx)
}

// SettingsRepository implementation.

func (p *Postgres) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	row, err := p.queries.GetShopSettings(ctx)
	if err != nil {
		return db.ShopSetting{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) UpdateShopSettings(ctx context.Context, params db.UpdateShopSettingsParams) (db.ShopSetting, error) {
	return p.queries.UpdateShopSettings(ctx, params)
}

func (p *Postgres) EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error {
	return p.queries.EnsureShopSettings(ctx, params)
}

// UpdateShopSettingsWithAudit persists settings and their audit entry atomically.

func (p *Postgres) UpdateShopSettingsWithAudit(ctx context.Context, params db.UpdateShopSettingsParams, audit db.CreateAuditLogParams) (db.ShopSetting, error) {
	var settings db.ShopSetting
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		settings, err = q.UpdateShopSettings(ctx, params)
		if err != nil {
			return err
		}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return settings, err
}

// Audited catalog mutations (BR-AUD-01).

func (p *Postgres) CreateProductWithAudit(ctx context.Context, params db.CreateProductParams, audit db.CreateAuditLogParams) (db.Product, error) {
	var product db.Product
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		product, err = q.CreateProduct(ctx, params)
		if err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: product.ID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return product, err
}

func (p *Postgres) UpdateProductWithAudit(ctx context.Context, params db.UpdateProductParams, audit db.CreateAuditLogParams) (db.Product, error) {
	var product db.Product
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		product, err = q.UpdateProduct(ctx, params)
		if err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: product.ID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return product, err
}

func (p *Postgres) ArchiveProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error {
	return p.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.ArchiveProduct(ctx, id)
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrNotFound
		}
		audit.EntityID = sql.NullInt64{Int64: id, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
}

func (p *Postgres) RestoreProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error {
	return p.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.RestoreProduct(ctx, id)
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrNotFound
		}
		audit.EntityID = sql.NullInt64{Int64: id, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
}

func (p *Postgres) SetProductImageWithAudit(ctx context.Context, params db.SetProductImageParams, audit db.CreateAuditLogParams) error {
	return p.inTx(ctx, func(q *db.Queries) error {
		if err := q.SetProductImage(ctx, params); err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: params.ID, Valid: true}
		_, err := q.CreateAuditLog(ctx, audit)
		return err
	})
}
