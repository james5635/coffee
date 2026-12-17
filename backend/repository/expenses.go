package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/james5635/coffee/backend/db"
)

func (p *Postgres) CreateExpense(ctx context.Context, params db.CreateExpenseParams) (db.Expense, error) {
	row, err := p.queries.CreateExpense(ctx, params)
	if err != nil {
		return db.Expense{}, err
	}
	return row, nil
}

func (p *Postgres) GetExpenseByID(ctx context.Context, id int64) (db.Expense, error) {
	row, err := p.queries.GetExpenseByID(ctx, id)
	if err != nil {
		return db.Expense{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) ListExpenses(ctx context.Context, category string, startDate, endDate string, pageSize, pageOffset int32) ([]db.Expense, error) {
	rows, err := p.queries.ListExpenses(ctx, db.ListExpensesParams{
		Category:   nullStringPtr(category),
		StartDate:  nullDatePtr(startDate),
		EndDate:    nullDatePtr(endDate),
		PageSize:   pageSize,
		PageOffset: pageOffset,
	})
	if err != nil {
		return nil, err
	}
	expenses := make([]db.Expense, 0, len(rows))
	for _, row := range rows {
		expenses = append(expenses, row)
	}
	return expenses, nil
}

func (p *Postgres) UpdateExpense(ctx context.Context, params db.UpdateExpenseParams) (db.Expense, error) {
	row, err := p.queries.UpdateExpense(ctx, params)
	if err != nil {
		return db.Expense{}, err
	}
	return row, nil
}

func (p *Postgres) DeleteExpense(ctx context.Context, id int64) error {
	return p.queries.DeleteExpense(ctx, id)
}

func nullStringPtr(v string) sql.NullString {
	if v == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: v, Valid: true}
}

func nullDatePtr(v string) sql.NullTime {
	if v == "" {
		return sql.NullTime{}
	}
	parsed, err := time.Parse("2006-01-02", v)
	if err != nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: parsed, Valid: true}
}
