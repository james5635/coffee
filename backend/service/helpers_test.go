package service

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/james5635/coffee/backend/db"
)

// staffPrincipal has every permission a cashier needs in the domain tests.
func staffPrincipal() context.Context {
	return ctxWithPrincipal(principal(1, []string{"cashier"}, []string{
		"order.create", "order.update_status", "order.cancel", "promotion.apply",
		"order.read.all", "payment.accept", "payment.refund",
	}))
}

// adminPrincipal has every permission an admin needs in the domain tests.
func adminPrincipal() context.Context {
	return ctxWithPrincipal(principal(9, []string{"admin"}, []string{
		"order.create", "order.update_status", "order.cancel", "promotion.apply",
		"order.read.all", "payment.accept", "payment.refund", "product.manage",
		"user.manage", "inventory.manage", "report.sales.read",
		"report.inventory.read", "report.financial.read", "audit.read",
		"settings.read", "settings.manage", "supplier.manage",
	}))
}

// sellableProduct is a catalog product row the order fake can serve.
func sellableProduct(price string) db.GetSellableProductRow {
	return db.GetSellableProductRow{ID: 1, Name: "Espresso", Price: price}
}

// readSchemaFiles concatenates the GraphQL schema documents.
func readSchemaFiles(t *testing.T) string {
	t.Helper()
	entries, err := os.ReadDir("../graphql/schema")
	if err != nil {
		t.Fatalf("read schema dir: %v", err)
	}
	var combined strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".graphqls") {
			continue
		}
		data, err := os.ReadFile("../graphql/schema/" + entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		combined.Write(data)
		combined.WriteString("\n")
	}
	return combined.String()
}

func sqlNullInt64(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: true}
}
