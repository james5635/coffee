package resolver

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
)

func graphID(id int64) string { return strconv.FormatInt(id, 10) }

func parseGraphID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%w: invalid ID", service.ErrInvalidInput)
	}
	return id, nil
}

func parseGraphMoney(value string) (service.Money, error) {
	money, err := utils.ParseMoney(value)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid amount", service.ErrInvalidInput)
	}
	return money, nil
}

// graphMoney normalizes a decimal string from the database to two decimals.

func graphMoney(value string) string {
	money, err := utils.ParseMoney(value)
	if err != nil {
		return value
	}
	return utils.FormatMoney(money)
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	copied := value.String
	return &copied
}

func nullableID(value sql.NullInt64) *string {
	if !value.Valid {
		return nil
	}
	id := graphID(value.Int64)
	return &id
}

func nullableTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	copied := value.Time
	return &copied
}

func derefBool(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// requireAdminGraphQL rejects the operation unless the caller is an admin.
func requireAdminGraphQL(ctx context.Context) error {
	principal, ok := utils.PrincipalFromContext(ctx)
	if !ok {
		return service.ErrUnauthenticated
	}
	if !principal.HasRole("admin") {
		return service.ErrForbidden
	}
	return nil
}

// requirePermissionGraphQL rejects the operation unless the caller holds the permission.
func requirePermissionGraphQL(ctx context.Context, permission string) error {
	principal, ok := utils.PrincipalFromContext(ctx)
	if !ok {
		return service.ErrUnauthenticated
	}
	if !principal.HasPermission(permission) {
		return service.ErrForbidden
	}
	return nil
}

func coalesceString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func nullableInt32(value sql.NullInt32) *int32 {
	if !value.Valid {
		return nil
	}
	copied := value.Int32
	return &copied
}
