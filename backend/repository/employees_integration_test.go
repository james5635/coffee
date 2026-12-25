package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
)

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
