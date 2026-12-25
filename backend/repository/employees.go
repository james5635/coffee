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
	return p.inTx(ctx, func(q *db.Queries) error {
		if err := guardLastActiveAdmin(ctx, q, id, !isActive); err != nil {
			return err
		}
		if err := q.SetEmployeeActive(ctx, db.SetEmployeeActiveParams{ID: id, IsActive: isActive}); err != nil {
			return err
		}
		if !isActive {
			return q.RevokeAllRefreshTokensForUser(ctx, id)
		}
		return nil
	})
}

func (p *Postgres) UpdateEmployeeProfile(ctx context.Context, params db.UpdateEmployeeProfileParams) (db.UpdateEmployeeProfileRow, error) {
	var row db.UpdateEmployeeProfileRow
	err := p.inTx(ctx, func(q *db.Queries) error {
		if err := guardLastActiveAdmin(ctx, q, params.ID, !params.IsActive); err != nil {
			return err
		}
		var err error
		row, err = q.UpdateEmployeeProfile(ctx, params)
		if err != nil {
			return err
		}
		if !params.IsActive {
			return q.RevokeAllRefreshTokensForUser(ctx, params.ID)
		}
		return nil
	})
	return row, err
}

func (p *Postgres) CountActiveAdmins(ctx context.Context) (int32, error) {
	return p.queries.CountActiveAdmins(ctx)
}

func (p *Postgres) RevokeAllRefreshTokensForUser(ctx context.Context, userID int64) error {
	return p.queries.RevokeAllRefreshTokensForUser(ctx, userID)
}
