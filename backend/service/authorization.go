package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/james5635/coffee/backend/utils"
)

func principalFor(ctx context.Context) (utils.Principal, error) {
	principal, ok := utils.PrincipalFromContext(ctx)
	if !ok {
		return utils.Principal{}, ErrUnauthenticated
	}
	return principal, nil
}

func requirePermission(principal utils.Principal, permission string) error {
	if !principal.HasPermission(permission) {
		return fmt.Errorf("%w: missing %s", ErrForbidden, permission)
	}
	return nil
}

func isStaff(principal utils.Principal) bool {
	return principal.HasRole("admin") || principal.HasRole("cashier") || principal.HasRole("barista")
}

// auditActorID returns the audit actor, or NULL for synthetic principals
// (the seeder runs before any user exists).
func auditActorID(userID int64) sql.NullInt64 {
	if userID <= 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: userID, Valid: true}
}
