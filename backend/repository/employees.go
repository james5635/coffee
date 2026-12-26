package repository

import (
	"context"
	"fmt"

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

// WithinEmployeeTx runs employee creation atomically: the account, its role
// and the employment profile commit together or not at all.
func (p *Postgres) WithinEmployeeTx(ctx context.Context, fn func(EmployeeTx) error) error {
	if fn == nil {
		return fmt.Errorf("employee transaction callback is required")
	}
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin employee transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(&postgresEmployeeTx{queries: p.queries.WithTx(tx)}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit employee transaction: %w", err)
	}
	return nil
}

type postgresEmployeeTx struct{ queries *db.Queries }

func (tx *postgresEmployeeTx) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	row, err := tx.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return db.User{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresEmployeeTx) GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error) {
	row, err := tx.queries.GetRoleByName(ctx, name)
	if err != nil {
		return db.GetRoleByNameRow{}, mapQueryError(err)
	}
	return row, nil
}

func (tx *postgresEmployeeTx) CreateUserWithRoleAndAudit(ctx context.Context, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error) {
	return createUserWithRoleAndAuditTx(ctx, tx.queries, params, roleID, audit)
}

func (tx *postgresEmployeeTx) ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error {
	return replaceUserRoleWithAuditTx(ctx, tx.queries, userID, roleID, audit)
}

func (tx *postgresEmployeeTx) ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error) {
	rows, err := tx.queries.ListUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	roles := make([]db.Role, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, db.Role{ID: row.ID, Name: row.Name, Description: row.Description})
	}
	return roles, nil
}

func (tx *postgresEmployeeTx) UpdateEmployeeProfileWithAudit(ctx context.Context, params db.UpdateEmployeeProfileParams, audit db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error) {
	return updateEmployeeProfileWithAuditTx(ctx, tx.queries, params, audit)
}

func (tx *postgresEmployeeTx) GetEmployeeByID(ctx context.Context, id int64) (db.GetEmployeeByIDRow, error) {
	row, err := tx.queries.GetEmployeeByID(ctx, id)
	if err != nil {
		return db.GetEmployeeByIDRow{}, mapQueryError(err)
	}
	return row, nil
}
