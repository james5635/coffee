package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	db "github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/testutil"
)

func authIntegrationDB(t *testing.T) *Postgres {
	t.Helper()
	conn := testutil.Postgres(t)
	return &Postgres{conn: conn, queries: db.New(conn)}
}

// Covers atomic customer registration: a failed role assignment must roll back
// the user insert instead of leaving an account with no role.
func TestCreateUserWithRoleRollsBackOnRoleAssignmentFailure(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	email := fmt.Sprintf("rollback.%d@example.com", time.Now().UnixNano())

	_, err := p.CreateUserWithRole(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Rollback",
	}, 999999999) // nonexistent role -> FK failure on role assignment
	if err == nil {
		t.Fatal("expected error when role assignment fails")
	}
	var count int
	if err := p.conn.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE email = $1", email).Scan(&count); err != nil {
		t.Fatalf("check users: %v", err)
	}
	if count != 0 {
		t.Fatalf("orphan user left behind: count = %d, want 0", count)
	}
}

func TestCreateUserWithRoleAssignsRoleAtomically(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	var roleID int64
	if err := p.conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = 'customer'").Scan(&roleID); err != nil {
		t.Fatalf("resolve customer role: %v", err)
	}
	email := fmt.Sprintf("atomic.%d@example.com", time.Now().UnixNano())

	user, err := p.CreateUserWithRole(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Atomic User",
	}, roleID)
	if err != nil {
		t.Fatalf("CreateUserWithRole: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	roles, err := p.ListUserRoles(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListUserRoles: %v", err)
	}
	if len(roles) != 1 || roles[0].ID != roleID {
		t.Fatalf("roles = %+v, want customer role %d", roles, roleID)
	}
}

// TestAuthRepositoryIntegration exercises the full auth repository surface
// against a live database. It is skipped when no database is available.
func TestAuthRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)

	var ownerAdminRoleID int64
	if err := p.conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = 'admin'").Scan(&ownerAdminRoleID); err != nil {
		t.Fatalf("resolve admin role: %v", err)
	}

	// Use a unique email so repeated runs don't collide with previously seeded rows.
	email := fmt.Sprintf("alice.integration.%d@example.com", time.Now().UnixNano())

	// Seed a user through the generated CreateUser query so role lookups have a subject.
	user, err := p.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Alice Integration",
		Phone:        sql.NullString{String: "555-0100", Valid: true},
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	if err := p.queries.AssignRoleToUser(ctx, db.AssignRoleToUserParams{
		UserID: user.ID,
		RoleID: ownerAdminRoleID,
	}); err != nil {
		t.Fatalf("AssignRoleToUser: %v", err)
	}

	// GetUserByEmail
	got, err := p.GetUserByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if got.ID != user.ID || got.Email != user.Email || !got.IsActive {
		t.Fatalf("GetUserByEmail returned unexpected user: %+v", got)
	}

	// GetUserByID
	got, err = p.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if got.ID != user.ID || got.Email != user.Email {
		t.Fatalf("GetUserByID returned unexpected user: %+v", got)
	}

	// GetUserByEmail missing -> ErrNotFound
	if _, err := p.GetUserByEmail(ctx, "nope@example.com"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetUserByEmail missing user: expected ErrNotFound, got %v", err)
	}

	// ListUserRoles
	roles, err := p.ListUserRoles(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListUserRoles: %v", err)
	}
	found := false
	for _, role := range roles {
		if role.ID == ownerAdminRoleID {
			found = true
		}
	}
	if !found {
		t.Fatalf("ListUserRoles did not include assigned role %d: %+v", ownerAdminRoleID, roles)
	}

	// ListRolePermissions for the admin role (seeded with all permissions).
	permissions, err := p.ListRolePermissions(ctx, ownerAdminRoleID)
	if err != nil {
		t.Fatalf("ListRolePermissions: %v", err)
	}
	if len(permissions) == 0 {
		t.Fatalf("ListRolePermissions returned no permissions for role %d", ownerAdminRoleID)
	}

	// InsertRefreshToken -> GetRefreshTokenByHash
	expiresAt := time.Now().Add(24 * time.Hour)
	tokenHash := fmt.Sprintf("hash-token-%d", time.Now().UnixNano())
	token, err := p.InsertRefreshToken(ctx, tokenHash, user.ID, expiresAt)
	if err != nil {
		t.Fatalf("InsertRefreshToken: %v", err)
	}
	if token.UserID != user.ID || token.TokenHash != tokenHash ||
		token.ExpiresAt.Unix() != expiresAt.Unix() || token.RevokedAt.Valid {
		t.Fatalf("InsertRefreshToken returned unexpected token: %+v", token)
	}

	gotToken, err := p.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash: %v", err)
	}
	if gotToken.ID != token.ID || gotToken.TokenHash != token.TokenHash || gotToken.RevokedAt.Valid {
		t.Fatalf("GetRefreshTokenByHash returned unexpected token: %+v", gotToken)
	}

	// GetRefreshTokenByHash missing -> ErrNotFound
	if _, err := p.GetRefreshTokenByHash(ctx, "unknown-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetRefreshTokenByHash missing: expected ErrNotFound, got %v", err)
	}

	// RevokeRefreshToken
	if err := p.RevokeRefreshToken(ctx, token.ID); err != nil {
		t.Fatalf("RevokeRefreshToken: %v", err)
	}
	revoked, err := p.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash after revoke: %v", err)
	}
	if !revoked.RevokedAt.Valid {
		t.Fatal("expected RevokedAt to be set after RevokeRefreshToken")
	}

	// Revoke is idempotent.
	if err := p.RevokeRefreshToken(ctx, token.ID); err != nil {
		t.Fatalf("second RevokeRefreshToken: %v", err)
	}
}

// TestRotateRefreshTokenIntegration verifies RotateRefreshToken revokes the
// presented token and inserts the rotated token atomically against a live
// database. It is skipped when no database is available.
func TestRotateRefreshTokenIntegration(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)

	email := fmt.Sprintf("alice.rotate.%d@example.com", time.Now().UnixNano())
	user, err := p.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Alice Rotate",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	// Seed an existing refresh token.
	oldHash := fmt.Sprintf("old-hash-%d", time.Now().UnixNano())
	oldToken, err := p.InsertRefreshToken(ctx, oldHash, user.ID, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("InsertRefreshToken: %v", err)
	}

	// Rotate: revoke old + insert new in a single transaction.
	newHash := fmt.Sprintf("new-hash-%d", time.Now().UnixNano())
	rotated, err := p.RotateRefreshToken(ctx, oldToken.ID, newHash, user.ID, time.Now().Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("RotateRefreshToken: %v", err)
	}

	// Old token is revoked.
	gotOld, err := p.GetRefreshTokenByHash(ctx, oldHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash old: %v", err)
	}
	if !gotOld.RevokedAt.Valid {
		t.Fatal("expected old token to be revoked after RotateRefreshToken")
	}

	// New token exists, is not revoked, and belongs to the user.
	gotNew, err := p.GetRefreshTokenByHash(ctx, newHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash new: %v", err)
	}
	if gotNew.ID != rotated.ID || gotNew.RevokedAt.Valid || gotNew.UserID != user.ID {
		t.Fatalf("expected rotated token present and not revoked: %+v", gotNew)
	}
}

// seedProfileUser inserts a bare user account and registers cleanup of the
// user and any linked customer record.
func seedProfileUser(t *testing.T, p *Postgres, displayName string) db.User {
	t.Helper()
	ctx := context.Background()
	user, err := p.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        fmt.Sprintf("profile.%d@example.com", time.Now().UnixNano()),
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  displayName,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM customers WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})
	return user
}

func seedProfileCustomer(t *testing.T, p *Postgres, user db.User) db.Customer {
	t.Helper()
	ctx := context.Background()
	customer, err := p.queries.CreateCustomer(ctx, db.CreateCustomerParams{
		UserID:      sql.NullInt64{Int64: user.ID, Valid: true},
		DisplayName: user.DisplayName,
		Email:       sql.NullString{String: user.Email, Valid: true},
	})
	if err != nil {
		t.Fatalf("CreateCustomer: %v", err)
	}
	return customer
}

// TestUpdateUserProfileAndCustomerSyncsBothRecords covers FR-CUST-02: one
// call updates the account and its linked customer record together.
func TestUpdateUserProfileAndCustomerSyncsBothRecords(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	user := seedProfileUser(t, p, "Original Name")
	seedProfileCustomer(t, p, user)

	updated, err := p.UpdateUserProfileAndCustomer(ctx, db.UpdateUserProfileParams{
		ID: user.ID, DisplayName: "Updated Name",
		Phone: sql.NullString{String: "555-0199", Valid: true},
	})
	if err != nil {
		t.Fatalf("UpdateUserProfileAndCustomer: %v", err)
	}
	if updated.DisplayName != "Updated Name" || updated.Phone.String != "555-0199" {
		t.Fatalf("updated account = %+v, want Updated Name / 555-0199", updated)
	}
	customer, err := p.GetCustomerByUserID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != "Updated Name" || customer.Phone.String != "555-0199" {
		t.Fatalf("customer record = %+v, want Updated Name / 555-0199", customer)
	}
}

func TestUpdateUserProfileAndCustomerWithoutCustomerRecord(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	user := seedProfileUser(t, p, "Staff Name")

	updated, err := p.UpdateUserProfileAndCustomer(ctx, db.UpdateUserProfileParams{
		ID: user.ID, DisplayName: "Staff Updated",
	})
	if err != nil {
		t.Fatalf("UpdateUserProfileAndCustomer for user without customer record: %v", err)
	}
	if updated.DisplayName != "Staff Updated" {
		t.Fatalf("updated account = %+v, want Staff Updated", updated)
	}
	if _, err := p.GetCustomerByUserID(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected no customer record, got %v", err)
	}
}

// TestUpdateUserProfileAndCustomerRollsBackOnCustomerFailure is the regression
// test for the split profile write: when the customer update fails, the
// account change must roll back too, leaving both profiles unchanged.
func TestUpdateUserProfileAndCustomerRollsBackOnCustomerFailure(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	user := seedProfileUser(t, p, "Original Name")
	customer := seedProfileCustomer(t, p, user)

	// Block every customer update so the second write in the transaction
	// fails after the account write has run.
	if _, err := p.conn.ExecContext(ctx, `DROP TRIGGER IF EXISTS fail_customer_profile_update ON customers`); err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	if _, err := p.conn.ExecContext(ctx, `DROP FUNCTION IF EXISTS fail_customer_profile_update()`); err != nil {
		t.Fatalf("drop function: %v", err)
	}
	if _, err := p.conn.ExecContext(ctx, `
		CREATE FUNCTION fail_customer_profile_update() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'customer update blocked';
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER fail_customer_profile_update BEFORE UPDATE ON customers
		FOR EACH ROW EXECUTE FUNCTION fail_customer_profile_update();
	`); err != nil {
		t.Fatalf("install failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DROP TRIGGER IF EXISTS fail_customer_profile_update ON customers")
		_, _ = p.conn.ExecContext(ctx, "DROP FUNCTION IF EXISTS fail_customer_profile_update()")
	})

	if _, err := p.UpdateUserProfileAndCustomer(ctx, db.UpdateUserProfileParams{
		ID: user.ID, DisplayName: "Should Roll Back",
		Phone: sql.NullString{String: "555-0000", Valid: true},
	}); err == nil {
		t.Fatal("expected error when the customer update is blocked")
	}
	got, err := p.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if got.DisplayName != "Original Name" || got.Phone.Valid {
		t.Fatalf("account change leaked despite customer failure: %+v, want Original Name with no phone", got)
	}
	gotCustomer, err := p.GetCustomerByUserID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if gotCustomer.ID != customer.ID || gotCustomer.DisplayName != "Original Name" || gotCustomer.Phone.Valid {
		t.Fatalf("customer record changed despite failure: %+v", gotCustomer)
	}
}

// TestUpdateUserProfileAndCustomerWithAuditSyncsAndAudits covers BR-AUD-01
// for the admin update path: account, customer record and audit entry land
// together.
func TestUpdateUserProfileAndCustomerWithAuditSyncsAndAudits(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	user := seedProfileUser(t, p, "Original Name")
	seedProfileCustomer(t, p, user)

	updated, err := p.UpdateUserProfileAndCustomerWithAudit(ctx, db.UpdateUserProfileParams{
		ID: user.ID, DisplayName: "Audited Name",
	}, db.CreateAuditLogParams{Action: "update", Entity: "user"})
	if err != nil {
		t.Fatalf("UpdateUserProfileAndCustomerWithAudit: %v", err)
	}
	if updated.DisplayName != "Audited Name" {
		t.Fatalf("updated account = %+v, want Audited Name", updated)
	}
	customer, err := p.GetCustomerByUserID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != "Audited Name" {
		t.Fatalf("customer record = %+v, want Audited Name", customer)
	}
	var audits int
	if err := p.conn.QueryRowContext(ctx,
		"SELECT count(*) FROM audit_logs WHERE entity = 'user' AND entity_id = $1", user.ID).Scan(&audits); err != nil {
		t.Fatalf("count audit logs: %v", err)
	}
	if audits != 1 {
		t.Fatalf("audit logs for user = %d, want 1", audits)
	}
}

// TestRotateRefreshTokenRejectsAlreadyRevokedToken is the regression test for
// refresh-token replay: rotating a token that was already rotated must fail
// instead of minting a second live session. The presented token is the only
// proof the caller holds, so the rotation has to be a compare-and-swap.
func TestRotateRefreshTokenRejectsAlreadyRevokedToken(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)

	email := fmt.Sprintf("alice.replay.%d@example.com", time.Now().UnixNano())
	user, err := p.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Alice Replay",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	originalHash := fmt.Sprintf("original-hash-%d", time.Now().UnixNano())
	original, err := p.InsertRefreshToken(ctx, originalHash, user.ID, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("InsertRefreshToken: %v", err)
	}

	firstHash := fmt.Sprintf("first-hash-%d", time.Now().UnixNano())
	if _, err := p.RotateRefreshToken(ctx, original.ID, firstHash, user.ID, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("first RotateRefreshToken: %v", err)
	}

	// Replaying the already-rotated token must be rejected.
	secondHash := fmt.Sprintf("second-hash-%d", time.Now().UnixNano())
	if _, err := p.RotateRefreshToken(ctx, original.ID, secondHash, user.ID, time.Now().Add(24*time.Hour)); !errors.Is(err, ErrConflict) {
		t.Fatalf("replaying a rotated token: expected ErrConflict, got %v", err)
	}

	// The replay must not have created a usable token.
	if _, err := p.GetRefreshTokenByHash(ctx, secondHash); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replayed rotation must not insert a token: got %v", err)
	}
}
