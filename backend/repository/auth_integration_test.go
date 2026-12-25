package repository

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/testutil"
)

// Covers BR-ACC-09: two concurrent admin removals must never leave zero active
// admins. LockActiveAdmins serializes the count and the update.
func TestConcurrentAdminChangesKeepLastActiveAdmin(t *testing.T) {
	ctx := context.Background()
	conn := testutil.Postgres(t)
	p := &Postgres{conn: conn, queries: db.New(conn)}

	var adminRoleID, cashierRoleID int64
	if err := conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = 'admin'").Scan(&adminRoleID); err != nil {
		t.Fatalf("resolve admin role: %v", err)
	}
	if err := conn.QueryRowContext(ctx, "SELECT id FROM roles WHERE name = 'cashier'").Scan(&cashierRoleID); err != nil {
		t.Fatalf("resolve cashier role: %v", err)
	}
	suffix := time.Now().UnixNano()
	primary, err := p.CreateUserWithRole(ctx, db.CreateUserParams{
		Email:        fmt.Sprintf("admin1.%d@example.com", suffix),
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "First Admin",
	}, adminRoleID)
	if err != nil {
		t.Fatalf("CreateUserWithRole primary: %v", err)
	}
	second, err := p.CreateUserWithRole(ctx, db.CreateUserParams{
		Email:        fmt.Sprintf("admin2.%d@example.com", suffix),
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Second Admin",
	}, adminRoleID)
	if err != nil {
		t.Fatalf("CreateUserWithRole second: %v", err)
	}
	t.Cleanup(func() {
		for _, id := range []int64{primary.ID, second.ID} {
			_, _ = conn.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", id)
			_, _ = conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
		}
	})

	noopAudit := db.CreateAuditLogParams{Action: "update", Entity: "user"}
	var succeeded atomic.Int32
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := p.ReplaceUserRoleWithAudit(ctx, primary.ID, cashierRoleID, noopAudit); err == nil {
			succeeded.Add(1)
		} else if err != ErrLastActiveAdmin {
			t.Errorf("demote primary admin: unexpected error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := p.SetUserActiveWithAudit(ctx, second.ID, false, noopAudit); err == nil {
			succeeded.Add(1)
		} else if err != ErrLastActiveAdmin {
			t.Errorf("deactivate second admin: unexpected error: %v", err)
		}
	}()
	wg.Wait()

	if got := succeeded.Load(); got != 1 {
		t.Fatalf("concurrent removals succeeded = %d, want 1", got)
	}
	activeAdmins, err := p.CountActiveAdmins(ctx)
	if err != nil {
		t.Fatalf("CountActiveAdmins: %v", err)
	}
	if activeAdmins != 1 {
		t.Fatalf("active admins = %d, want 1", activeAdmins)
	}

	// With one active admin left, neither a role demotion nor a status change
	// may succeed even when issued concurrently through different repositories.
	var remainingID int64
	if err := conn.QueryRowContext(ctx, `SELECT u.id FROM users u JOIN user_roles ur ON ur.user_id = u.id WHERE ur.role_id = $1 AND u.is_active ORDER BY u.id LIMIT 1`, adminRoleID).Scan(&remainingID); err != nil {
		t.Fatalf("resolve remaining admin: %v", err)
	}
	var blocked atomic.Int32
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := p.ReplaceUserRoleWithAudit(ctx, remainingID, cashierRoleID, noopAudit); err == ErrLastActiveAdmin {
			blocked.Add(1)
		} else if err != nil {
			t.Errorf("demote last admin: unexpected error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := p.SetEmployeeActive(ctx, remainingID, false); err == ErrLastActiveAdmin {
			blocked.Add(1)
		} else if err != nil {
			t.Errorf("deactivate last admin: unexpected error: %v", err)
		}
	}()
	wg.Wait()
	if got := blocked.Load(); got != 2 {
		t.Fatalf("blocked removals = %d, want 2", got)
	}
	activeAdmins, err = p.CountActiveAdmins(ctx)
	if err != nil {
		t.Fatalf("CountActiveAdmins: %v", err)
	}
	if activeAdmins != 1 {
		t.Fatalf("active admins after guard = %d, want 1", activeAdmins)
	}
}
