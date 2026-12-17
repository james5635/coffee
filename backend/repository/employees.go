package repository

import (
	"context"

	"github.com/james5635/coffee/backend/db"
)

var _ EmployeeRepository = (*Postgres)(nil)

func (p *Postgres) ListEmployees(ctx context.Context) ([]db.ListEmployeesRow, error) {
	return p.queries.ListEmployees(ctx)
}

func (p *Postgres) GetEmployeeByID(ctx context.Context, id int64) (db.GetEmployeeByIDRow, error) {
	row, err := p.queries.GetEmployeeByID(ctx, id)
	if err != nil {
		return db.GetEmployeeByIDRow{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) SetEmployeeActive(ctx context.Context, id int64, isActive bool) error {
	return p.queries.SetEmployeeActive(ctx, db.SetEmployeeActiveParams{ID: id, IsActive: isActive})
}

func (p *Postgres) UpdateEmployeeProfile(ctx context.Context, params db.UpdateEmployeeProfileParams) (db.UpdateEmployeeProfileRow, error) {
	row, err := p.queries.UpdateEmployeeProfile(ctx, params)
	if err != nil {
		return db.UpdateEmployeeProfileRow{}, err
	}
	return row, nil
}

func (p *Postgres) CountActiveAdmins(ctx context.Context) (int32, error) {
	return p.queries.CountActiveAdmins(ctx)
}

func (p *Postgres) RevokeAllRefreshTokensForUser(ctx context.Context, userID int64) error {
	return p.queries.RevokeAllRefreshTokensForUser(ctx, userID)
}
