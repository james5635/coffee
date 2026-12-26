package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/james5635/coffee/backend/db"
)

var _ AuthRepository = (*Postgres)(nil)

// GetUserByEmail returns the user with the given email, or ErrNotFound when none exists.
func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	row, err := p.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return db.User{}, mapQueryError(err)
	}
	return row, nil
}

// GetUserByID returns the user with the given ID, or ErrNotFound when none exists.
func (p *Postgres) GetUserByID(ctx context.Context, userID int64) (db.User, error) {
	row, err := p.queries.GetUserByID(ctx, userID)
	if err != nil {
		return db.User{}, mapQueryError(err)
	}
	return row, nil
}

// CreateUser inserts a user account.
func (p *Postgres) CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	return p.queries.CreateUser(ctx, params)
}

// GetRoleByName returns the role with the given name, or ErrNotFound.
func (p *Postgres) GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error) {
	row, err := p.queries.GetRoleByName(ctx, name)
	if err != nil {
		return db.GetRoleByNameRow{}, mapQueryError(err)
	}
	return row, nil
}

// AssignRoleToUser grants a role to a user (idempotent).
func (p *Postgres) AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error {
	return p.queries.AssignRoleToUser(ctx, params)
}

// UpdateUserProfile updates the user's display name and phone.
func (p *Postgres) UpdateUserProfile(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error) {
	row, err := p.queries.UpdateUserProfile(ctx, params)
	if err != nil {
		return db.User{}, mapQueryError(err)
	}
	return row, nil
}

// UpdateUserPassword replaces the user's password hash.
func (p *Postgres) UpdateUserPassword(ctx context.Context, params db.UpdateUserPasswordParams) (db.User, error) {
	row, err := p.queries.UpdateUserPassword(ctx, params)
	if err != nil {
		return db.User{}, mapQueryError(err)
	}
	return row, nil
}

// ListUserRoles returns the roles assigned to the given user, ordered by role name.
func (p *Postgres) ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error) {
	rows, err := p.queries.ListUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	roles := make([]db.Role, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, db.Role{ID: row.ID, Name: row.Name, Description: row.Description})
	}
	return roles, nil
}

// ListRolePermissions returns the permissions granted to the given role, ordered by permission code.
func (p *Postgres) ListRolePermissions(ctx context.Context, roleID int64) ([]db.Permission, error) {
	rows, err := p.queries.ListRolePermissions(ctx, roleID)
	if err != nil {
		return nil, err
	}
	permissions := make([]db.Permission, 0, len(rows))
	for _, row := range rows {
		permissions = append(permissions, db.Permission{ID: row.ID, Code: row.Code, Description: row.Description})
	}
	return permissions, nil
}

// InsertRefreshToken persists a new refresh token and returns the stored row.
func (p *Postgres) InsertRefreshToken(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error) {
	return p.queries.InsertRefreshToken(ctx, db.InsertRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
}

// GetRefreshTokenByHash returns the refresh token matching the given hash, or ErrNotFound when none exists.
func (p *Postgres) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error) {
	row, err := p.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return db.RefreshToken{}, mapQueryError(err)
	}
	return row, nil
}

// RevokeRefreshToken marks the refresh token with the given ID as revoked.
// It is idempotent: revoking an already-revoked token is a no-op.
func (p *Postgres) RevokeRefreshToken(ctx context.Context, tokenID int64) error {
	return p.queries.RevokeRefreshToken(ctx, tokenID)
}

// RotateRefreshToken revokes the refresh token with the given ID and inserts a
// new refresh token for the user in a single transaction. If either operation
// fails the transaction is rolled back, so a user is never left with a revoked
// token and no replacement.
//
// The revoke is a compare-and-swap: it only applies while the token is still
// active. Replaying an already-rotated token revokes nothing and returns
// ErrConflict, so a stolen token cannot be exchanged for a second live
// session.
func (p *Postgres) RotateRefreshToken(ctx context.Context, tokenID int64, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return db.RefreshToken{}, fmt.Errorf("begin rotation transaction: %w", err)
	}
	defer tx.Rollback()
	qtx := p.queries.WithTx(tx)
	revoked, err := qtx.RevokeRefreshTokenIfActive(ctx, tokenID)
	if err != nil {
		return db.RefreshToken{}, fmt.Errorf("revoke refresh token: %w", err)
	}
	if revoked == 0 {
		return db.RefreshToken{}, ErrConflict
	}
	row, err := qtx.InsertRefreshToken(ctx, db.InsertRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return db.RefreshToken{}, fmt.Errorf("insert refresh token: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return db.RefreshToken{}, fmt.Errorf("commit rotation transaction: %w", err)
	}
	return row, nil
}

// ListUsers returns user accounts with their assigned role, optionally filtered.
func (p *Postgres) ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.ListUsersRow, error) {
	return p.queries.ListUsers(ctx, db.ListUsersParams{
		Q: nullStringQ(q), PageSize: pageSize, PageOffset: pageOffset,
	})
}

// SetUserActive activates or deactivates an account.
func (p *Postgres) SetUserActive(ctx context.Context, id int64, isActive bool) error {
	rows, err := p.queries.SetUserActive(ctx, db.SetUserActiveParams{ID: id, IsActive: isActive})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// RemoveRoleFromUser removes a role assignment.
func (p *Postgres) RemoveRoleFromUser(ctx context.Context, params db.RemoveRoleFromUserParams) error {
	return p.queries.RemoveRoleFromUser(ctx, params)
}

// ListRoles returns every role.
func (p *Postgres) ListRoles(ctx context.Context) ([]db.Role, error) {
	return p.queries.ListRoles(ctx)
}

// Audited user/role administration (BR-AUD-01).

// ReplaceUserRoleWithAudit removes every role, assigns the new one and writes the
// audit entry in one transaction (BR-GEN-02).
func (p *Postgres) ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error {
	return p.inTx(ctx, func(q *db.Queries) error {
		return replaceUserRoleWithAuditTx(ctx, q, userID, roleID, audit)
	})
}

// replaceUserRoleWithAuditTx is the transaction-scoped form of
// ReplaceUserRoleWithAudit, shared with the employee-creation transaction.
func replaceUserRoleWithAuditTx(ctx context.Context, q *db.Queries, userID, roleID int64, audit db.CreateAuditLogParams) error {
	adminRole, err := q.GetRoleByName(ctx, "admin")
	if err != nil {
		return err
	}
	if err := guardLastActiveAdmin(ctx, q, userID, roleID != adminRole.ID); err != nil {
		return err
	}
	if err := q.RemoveAllRolesFromUser(ctx, userID); err != nil {
		return err
	}
	if err := q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: userID, RoleID: roleID}); err != nil {
		return err
	}
	audit.EntityID = sql.NullInt64{Int64: userID, Valid: true}
	_, err = q.CreateAuditLog(ctx, audit)
	return err
}

func (p *Postgres) SetUserActiveWithAudit(ctx context.Context, userID int64, isActive bool, audit db.CreateAuditLogParams) error {
	return p.inTx(ctx, func(q *db.Queries) error {
		if err := guardLastActiveAdmin(ctx, q, userID, !isActive); err != nil {
			return err
		}
		rows, err := q.SetUserActive(ctx, db.SetUserActiveParams{ID: userID, IsActive: isActive})
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrNotFound
		}
		if !isActive {
			if err := q.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
				return err
			}
		}
		audit.EntityID = sql.NullInt64{Int64: userID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
}

func (p *Postgres) UpdateUserProfileWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error) {
	var user db.User
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		user, err = q.UpdateUserProfile(ctx, params)
		if err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: user.ID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return user, err
}

// UpdateUserProfileAndCustomer updates the account profile and, when the
// account has a linked customer record, that record in one transaction, so a
// failed customer write rolls the account change back instead of leaving the
// two profiles disagreeing (FR-CUST-02).
func (p *Postgres) UpdateUserProfileAndCustomer(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error) {
	var user db.User
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		user, err = updateUserProfileAndCustomerTx(ctx, q, params, nil)
		return err
	})
	return user, err
}

// UpdateUserProfileAndCustomerWithAudit is UpdateUserProfileAndCustomer plus
// the audit entry, all in the same transaction (BR-AUD-01).
func (p *Postgres) UpdateUserProfileAndCustomerWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error) {
	var user db.User
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		user, err = updateUserProfileAndCustomerTx(ctx, q, params, &audit)
		return err
	})
	return user, err
}

// updateUserProfileAndCustomerTx is the transaction-scoped form of the two
// UpdateUserProfileAndCustomer methods.
func updateUserProfileAndCustomerTx(ctx context.Context, q *db.Queries, params db.UpdateUserProfileParams, audit *db.CreateAuditLogParams) (db.User, error) {
	user, err := q.UpdateUserProfile(ctx, params)
	if err != nil {
		return db.User{}, err
	}
	customer, err := q.GetCustomerByUserID(ctx, sql.NullInt64{Int64: params.ID, Valid: true})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return db.User{}, err
		}
		// Staff accounts have no linked customer record; the account
		// update alone stands.
	} else if _, err := q.UpdateCustomerProfile(ctx, db.UpdateCustomerProfileParams{
		ID: customer.ID, DisplayName: params.DisplayName, Phone: params.Phone,
	}); err != nil {
		return db.User{}, err
	}
	if audit != nil {
		audit.EntityID = sql.NullInt64{Int64: user.ID, Valid: true}
		if _, err := q.CreateAuditLog(ctx, *audit); err != nil {
			return db.User{}, err
		}
	}
	return user, nil
}

// CreateUserWithRole creates a user account and assigns its role in one
// transaction, so a failed role assignment never leaves an orphan user.
func (p *Postgres) CreateUserWithRole(ctx context.Context, params db.CreateUserParams, roleID int64) (db.User, error) {
	var user db.User
	err := p.inTx(ctx, func(q *db.Queries) error {
		created, err := q.CreateUser(ctx, params)
		if err != nil {
			return err
		}
		if err := q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: created.ID, RoleID: roleID}); err != nil {
			return err
		}
		user = created
		return nil
	})
	return user, err
}

// CreateUserWithRoleAndAudit creates a staff account, assigns its role and
// writes the audit entry in one transaction (BR-AUD-01).
func (p *Postgres) CreateUserWithRoleAndAudit(ctx context.Context, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error) {
	var user db.User
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		user, err = createUserWithRoleAndAuditTx(ctx, q, params, roleID, audit)
		return err
	})
	return user, err
}

// createUserWithRoleAndAuditTx is the transaction-scoped form of
// CreateUserWithRoleAndAudit, shared with the employee-creation transaction.
func createUserWithRoleAndAuditTx(ctx context.Context, q *db.Queries, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error) {
	created, err := q.CreateUser(ctx, params)
	if err != nil {
		return db.User{}, err
	}
	if err := q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: created.ID, RoleID: roleID}); err != nil {
		return db.User{}, err
	}
	audit.EntityID = sql.NullInt64{Int64: created.ID, Valid: true}
	if _, err := q.CreateAuditLog(ctx, audit); err != nil {
		return db.User{}, err
	}
	return db.User{
		ID: created.ID, Email: created.Email, PasswordHash: created.PasswordHash,
		DisplayName: created.DisplayName, Phone: created.Phone, IsActive: created.IsActive,
		CreatedAt: created.CreatedAt, UpdatedAt: created.UpdatedAt,
	}, nil
}

// UpdateEmployeeProfileWithAudit persists the employment profile and its audit
// entry atomically.
func (p *Postgres) UpdateEmployeeProfileWithAudit(ctx context.Context, params db.UpdateEmployeeProfileParams, audit db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error) {
	var row db.UpdateEmployeeProfileRow
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		row, err = updateEmployeeProfileWithAuditTx(ctx, q, params, audit)
		return err
	})
	return row, err
}

// updateEmployeeProfileWithAuditTx is the transaction-scoped form of
// UpdateEmployeeProfileWithAudit, shared with the employee-creation transaction.
func updateEmployeeProfileWithAuditTx(ctx context.Context, q *db.Queries, params db.UpdateEmployeeProfileParams, audit db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error) {
	if err := guardLastActiveAdmin(ctx, q, params.ID, !params.IsActive); err != nil {
		return db.UpdateEmployeeProfileRow{}, err
	}
	row, err := q.UpdateEmployeeProfile(ctx, params)
	if err != nil {
		return db.UpdateEmployeeProfileRow{}, err
	}
	audit.EntityID = sql.NullInt64{Int64: row.ID, Valid: true}
	if _, err := q.CreateAuditLog(ctx, audit); err != nil {
		return db.UpdateEmployeeProfileRow{}, err
	}
	return row, nil
}
