package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
)

func employeeTxRoleID(t *testing.T, ctx context.Context, conn *sql.DB, name string) int64 {
	t.Helper()
	var id int64
	if err := conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = $1", name).Scan(&id); err != nil {
		t.Fatalf("resolve %s role: %v", name, err)
	}
	return id
}

func cleanupUser(t *testing.T, conn *sql.DB, id int64) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "DELETE FROM user_roles WHERE user_id = $1", id)
		_, _ = conn.ExecContext(context.Background(), "DELETE FROM audit_logs WHERE entity_id = $1", id)
		_, _ = conn.ExecContext(context.Background(), "DELETE FROM users WHERE id = $1", id)
	})
}

// Covers the employee creation bug: when the profile write fails, the
// account and role writes in the same WithinEmployeeTx must roll back,
// leaving no staff account without its employee record.
func TestWithinEmployeeTxRollsBackAccountOnProfileFailure(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	cashierID := employeeTxRoleID(t, ctx, p.conn, "cashier")
	email := fmt.Sprintf("rollback.%d@example.com", time.Now().UnixNano())

	err := p.WithinEmployeeTx(ctx, func(tx EmployeeTx) error {
		user, err := tx.CreateUserWithRoleAndAudit(ctx, db.CreateUserParams{
			Email: email, PasswordHash: "$argon2id$test", DisplayName: "Rollback User",
		}, cashierID, db.CreateAuditLogParams{Action: "create", Entity: "user", AfterSummary: "role=cashier"})
		if err != nil {
			return err
		}
		// A profile write for a different, non-existent user fails, so the
		// whole transaction must roll back.
		_, err = tx.UpdateEmployeeProfileWithAudit(ctx, db.UpdateEmployeeProfileParams{
			ID: user.ID + 100000, DisplayName: "Rollback User", IsActive: true,
		}, db.CreateAuditLogParams{Action: "create", Entity: "employee"})
		return err
	})
	if err == nil {
		t.Fatal("expected profile write failure, got nil")
	}
	if _, err := p.GetUserByEmail(ctx, email); !errors.Is(err, ErrNotFound) {
		t.Fatalf("account survived rollback: GetUserByEmail err = %v", err)
	}
	var users int
	if err := p.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = $1", email).Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if users != 0 {
		t.Fatalf("expected 0 users after rollback, got %d", users)
	}
}

// Covers WithinEmployeeTx happy path: account, role and profile commit
// together.
func TestWithinEmployeeTxCommitsAccountAndProfile(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)
	cashierID := employeeTxRoleID(t, ctx, p.conn, "cashier")
	email := fmt.Sprintf("commit.%d@example.com", time.Now().UnixNano())

	err := p.WithinEmployeeTx(ctx, func(tx EmployeeTx) error {
		user, err := tx.CreateUserWithRoleAndAudit(ctx, db.CreateUserParams{
			Email: email, PasswordHash: "$argon2id$test", DisplayName: "Commit User",
		}, cashierID, db.CreateAuditLogParams{Action: "create", Entity: "user", AfterSummary: "role=cashier"})
		if err != nil {
			return err
		}
		cleanupUser(t, p.conn, user.ID)
		if _, err := tx.UpdateEmployeeProfileWithAudit(ctx, db.UpdateEmployeeProfileParams{
			ID: user.ID, DisplayName: "Commit User", Position: "Cashier", IsActive: true,
		}, db.CreateAuditLogParams{Action: "create", Entity: "employee"}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithinEmployeeTx: %v", err)
	}
	row, err := p.GetEmployeeByID(ctx, mustEmployeeID(t, ctx, p.conn, email))
	if err != nil {
		t.Fatalf("GetEmployeeByID: %v", err)
	}
	if row.RoleName != "cashier" || row.Position != "Cashier" || !row.IsActive {
		t.Fatalf("committed employee = %+v, want active cashier at Cashier", row)
	}
}

func mustEmployeeID(t *testing.T, ctx context.Context, conn *sql.DB, email string) int64 {
	t.Helper()
	var id int64
	if err := conn.QueryRowContext(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&id); err != nil {
		t.Fatalf("resolve user id for %s: %v", email, err)
	}
	return id
}

// Covers the employee status update: UpdateEmployeeProfile must persist
// is_active, not just profile fields, so deactivation cannot silently fail.
func TestUpdateEmployeeProfilePersistsIsActive(t *testing.T) {
	ctx := context.Background()
	p := authIntegrationDB(t)

	var roleID int64
	if err := p.conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = 'cashier'").Scan(&roleID); err != nil {
		t.Fatalf("resolve cashier role: %v", err)
	}
	email := fmt.Sprintf("status.%d@example.com", time.Now().UnixNano())
	user, err := p.CreateUserWithRole(ctx, db.CreateUserParams{
		Email: email, PasswordHash: "$2a$10$integrationtestdummyhash", DisplayName: "Status User",
	}, roleID)
	if err != nil {
		t.Fatalf("CreateUserWithRole: %v", err)
	}
	t.Cleanup(func() {
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", user.ID)
		_, _ = p.conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	row, err := p.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID:          user.ID,
		DisplayName: "Status User",
		Position:    "Cashier",
		IsActive:    false,
	})
	if err != nil {
		t.Fatalf("UpdateEmployeeProfile deactivate: %v", err)
	}
	if row.IsActive {
		t.Fatal("returned row still active after deactivation")
	}
	var active bool
	if err := p.conn.QueryRowContext(ctx, "SELECT is_active FROM users WHERE id = $1", user.ID).Scan(&active); err != nil {
		t.Fatalf("check is_active: %v", err)
	}
	if active {
		t.Fatal("database still active after deactivation")
	}

	row, err = p.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID:          user.ID,
		DisplayName: "Status User",
		Position:    "Cashier",
		IsActive:    true,
	})
	if err != nil {
		t.Fatalf("UpdateEmployeeProfile reactivate: %v", err)
	}
	if !row.IsActive {
		t.Fatal("returned row still inactive after reactivation")
	}
	if err := p.conn.QueryRowContext(ctx, "SELECT is_active FROM users WHERE id = $1", user.ID).Scan(&active); err != nil {
		t.Fatalf("check is_active: %v", err)
	}
	if !active {
		t.Fatal("database still inactive after reactivation")
	}
}
