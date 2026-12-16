package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/james5635/coffee/backend/db"
)

var _ ReportsRepository = (*Postgres)(nil)

func (p *Postgres) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	row, err := p.queries.GetShopSettings(ctx)
	if err != nil {
		return db.ShopSetting{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) PeriodTotals(ctx context.Context, start, end time.Time) (db.PeriodTotalsRow, error) {
	row, err := p.queries.PeriodTotals(ctx, db.PeriodTotalsParams{CreatedAt: start, CreatedAt_2: end})
	if err != nil {
		return db.PeriodTotalsRow{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) PeriodOrderCount(ctx context.Context, start, end time.Time) (int64, error) {
	count, err := p.queries.PeriodOrderCount(ctx, db.PeriodOrderCountParams{CreatedAt: start, CreatedAt_2: end})
	if err != nil {
		return 0, fmt.Errorf("reports: period order count: %w", err)
	}
	return int64(count), nil
}

func (p *Postgres) SalesTrend(ctx context.Context, timezone string, days int32) ([]db.SalesTrendRow, error) {
	return p.queries.SalesTrend(ctx, db.SalesTrendParams{Column1: timezone, Column2: days})
}

func (p *Postgres) TopItems(ctx context.Context, start, end time.Time, limit int32) ([]db.TopItemsRow, error) {
	return p.queries.TopItems(ctx, db.TopItemsParams{CreatedAt: start, CreatedAt_2: end, Limit: limit})
}

func (p *Postgres) HourlyOrderCounts(ctx context.Context, start, end time.Time, timezone string) ([]db.HourlyOrderCountsRow, error) {
	return p.queries.HourlyOrderCounts(ctx, db.HourlyOrderCountsParams{
		CreatedAt: start, CreatedAt_2: end, Column3: timezone,
	})
}

func (p *Postgres) PaymentMethodTotals(ctx context.Context, start, end time.Time) ([]db.PaymentMethodTotalsRow, error) {
	return p.queries.PaymentMethodTotals(ctx, db.PaymentMethodTotalsParams{CreatedAt: start, CreatedAt_2: end})
}

func (p *Postgres) RefundTotals(ctx context.Context, start, end time.Time) (db.RefundTotalsRow, error) {
	row, err := p.queries.RefundTotals(ctx, db.RefundTotalsParams{CreatedAt: start, CreatedAt_2: end})
	if err != nil {
		return db.RefundTotalsRow{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) RecentRefunds(ctx context.Context, limit int32) ([]db.RecentRefundsRow, error) {
	return p.queries.RecentRefunds(ctx, limit)
}
