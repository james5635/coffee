package repository

import (
	"context"
	"database/sql"

	"github.com/james5635/coffee/backend/db"
)

var _ PromotionRepository = (*Postgres)(nil)

func (p *Postgres) CreatePromotion(ctx context.Context, params db.CreatePromotionParams) (db.Promotion, error) {
	row, err := p.queries.CreatePromotion(ctx, params)
	if err != nil {
		return db.Promotion{}, err
	}
	return row, nil
}

func (p *Postgres) GetPromotionByID(ctx context.Context, id int64) (db.Promotion, error) {
	row, err := p.queries.GetPromotionByID(ctx, id)
	if err != nil {
		return db.Promotion{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error) {
	row, err := p.queries.GetPromotionByCode(ctx, code)
	if err != nil {
		return db.Promotion{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListPromotions(ctx context.Context, isActive *bool, pageSize, pageOffset int32) ([]db.Promotion, error) {
	rows, err := p.queries.ListPromotions(ctx, db.ListPromotionsParams{
		IsActive:   nullBoolPtr(isActive),
		PageSize:   pageSize,
		PageOffset: pageOffset,
	})
	if err != nil {
		return nil, err
	}
	promotions := make([]db.Promotion, 0, len(rows))
	for _, row := range rows {
		promotions = append(promotions, row)
	}
	return promotions, nil
}

func (p *Postgres) ListActivePublicPromotions(ctx context.Context) ([]db.Promotion, error) {
	return p.queries.ListActivePublicPromotions(ctx)
}

func (p *Postgres) UpdatePromotion(ctx context.Context, params db.UpdatePromotionParams) (db.Promotion, error) {
	row, err := p.queries.UpdatePromotion(ctx, params)
	if err != nil {
		return db.Promotion{}, err
	}
	return row, nil
}

func (p *Postgres) DeactivatePromotion(ctx context.Context, id int64) error {
	return p.queries.DeactivatePromotion(ctx, id)
}

func (p *Postgres) CountPromotionUses(ctx context.Context, promotionID int64) (int32, error) {
	return p.queries.CountPromotionUses(ctx, promotionID)
}

func (p *Postgres) CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error) {
	return p.queries.CountPromotionUsesByCustomer(ctx, db.CountPromotionUsesByCustomerParams{
		PromotionID: promotionID,
		CustomerID:  sql.NullInt64{Int64: customerID, Valid: true},
	})
}

func (p *Postgres) PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error) {
	return p.queries.PromotionUseExistsForOrder(ctx, orderID)
}

func (p *Postgres) CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error) {
	return p.queries.CreatePromotionUse(ctx, params)
}

func nullBoolPtr(v *bool) sql.NullBool {
	if v == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *v, Valid: true}
}
