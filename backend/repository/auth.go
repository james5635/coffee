package repository

import (
	"context"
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
