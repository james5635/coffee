package service

import (
	"context"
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
	return principal.HasRole("owner_admin") || principal.HasRole("manager") ||
		principal.HasRole("cashier") || principal.HasRole("barista")
}

func isBaristaOnly(principal utils.Principal) bool {
	return principal.HasRole("barista") && !principal.HasRole("owner_admin") &&
		!principal.HasRole("manager") && !principal.HasRole("cashier")
}
