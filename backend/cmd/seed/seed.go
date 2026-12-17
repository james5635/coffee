package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"

	"golang.org/x/crypto/bcrypt"
)

// objectStore is the object storage surface used by the seeder.
type objectStore interface {
	Put(ctx context.Context, key string, body io.Reader, contentType string) error
	Delete(ctx context.Context, key string) error
}

const demoPassword = "password123"

// Seed inserts the base demo data and regenerates the report demo dataset.
// It is idempotent: running it repeatedly leaves the same rows.
func Seed(ctx context.Context, conn *sql.DB, objects objectStore) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer tx.Rollback()
	if err := seedCatalog(ctx, tx); err != nil {
		return fmt.Errorf("seed catalog: %w", err)
	}
	if err := seedPeople(ctx, tx); err != nil {
		return fmt.Errorf("seed people: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}
	if err := seedReportDemo(ctx, conn); err != nil {
		return fmt.Errorf("seed report demo: %w", err)
	}
	return syncImages(ctx, objects)
}

// execID runs an INSERT ... RETURNING id statement and returns the id.
func execID(ctx context.Context, tx *sql.Tx, query string, args ...any) (int64, error) {
	var id int64
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("%w", err)
	}
	return id, nil
}

// seedCatalog inserts the shop settings, menu, modifiers, inventory and
// recipes. Each statement is idempotent (ON CONFLICT).
func seedCatalog(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO shop_settings (id, name, currency, timezone, tax_rate)
		VALUES (1, 'Coffee Shop', 'USD', 'Asia/Phnom_Penh', 0)
		ON CONFLICT (id) DO NOTHING`); err != nil {
		return fmt.Errorf("shop settings: %w", err)
	}

	categoryIDs := make(map[string]int64)
	for _, category := range []struct {
		name        string
		description string
		sortOrder   int32
	}{
		{"Coffee", "Espresso and brewed coffee", 1},
		{"Tea", "Tea and other non-coffee drinks", 2},
		{"Pastries", "Fresh pastries", 3},
	} {
		id, err := execID(ctx, tx, `
			INSERT INTO categories (name, description, sort_order)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`, category.name, category.description, category.sortOrder)
		if err != nil {
			return fmt.Errorf("category %q: %w", category.name, err)
		}
		categoryIDs[category.name] = id
	}

	var supplierID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO suppliers (name, notes)
		VALUES ('House Roaster', 'Demo supplier')
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`).Scan(&supplierID); err != nil {
		return fmt.Errorf("supplier: %w", err)
	}

	productIDs := make(map[string]int64)
	for _, product := range []struct {
		category    string
		name        string
		description string
		price       string
		sku         string
	}{
		{"Coffee", "Espresso", "Double shot of house espresso", "2.50", "DRINK-ESP"},
		{"Coffee", "Cappuccino", "Espresso with steamed milk and foam", "3.75", "DRINK-CAP"},
		{"Tea", "Black Tea", "Cup of black tea", "2.75", "DRINK-TEA"},
		{"Pastries", "Butter Croissant", "Flaky butter croissant", "3.25", "FOOD-CRO"},
	} {
		id, err := execID(ctx, tx, `
			INSERT INTO products (category_id, name, description, price, sku)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (sku) DO UPDATE SET sku = EXCLUDED.sku
			RETURNING id`,
			categoryIDs[product.category], product.name, product.description, product.price, product.sku)
		if err != nil {
			return fmt.Errorf("product %q: %w", product.sku, err)
		}
		productIDs[product.sku] = id
	}

	groupID, err := execID(ctx, tx, `
		INSERT INTO modifier_groups (name, min_selections, max_selections, is_required)
		VALUES ('Milk choice', 0, 1, FALSE)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`)
	if err != nil {
		return fmt.Errorf("modifier group: %w", err)
	}
	for _, modifier := range []struct {
		name       string
		priceDelta string
		sortOrder  int32
	}{
		{"Whole milk", "0.00", 1},
		{"Oat milk", "0.75", 2},
		{"Almond milk", "0.75", 3},
	} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO modifiers (group_id, name, price_delta, sort_order)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (group_id, name) DO UPDATE SET name = EXCLUDED.name`,
			groupID, modifier.name, modifier.priceDelta, modifier.sortOrder); err != nil {
			return fmt.Errorf("modifier %q: %w", modifier.name, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO product_modifier_groups (product_id, group_id, sort_order)
		VALUES ($1, $2, 1)
		ON CONFLICT (product_id, group_id) DO NOTHING`, productIDs["DRINK-CAP"], groupID); err != nil {
		return fmt.Errorf("attach modifier group: %w", err)
	}

	inventoryIDs := make(map[string]int64)
	for _, item := range []struct {
		name         string
		unit         string
		lowThreshold string
		unitCost     string
	}{
		{"Espresso beans", "g", "500", "0.0250"},
		{"Whole milk", "ml", "2000", "0.0015"},
		{"Black tea leaves", "g", "200", "0.0180"},
		{"Croissants", "each", "6", "1.1000"},
	} {
		id, err := execID(ctx, tx, `
			INSERT INTO inventory_items (name, unit, low_stock_threshold, supplier_id, unit_cost)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`,
			item.name, item.unit, item.lowThreshold, supplierID, item.unitCost)
		if err != nil {
			return fmt.Errorf("inventory item %q: %w", item.name, err)
		}
		inventoryIDs[item.name] = id
	}

	for _, recipe := range []struct {
		sku        string
		ingredient string
		quantity   string
	}{
		{"DRINK-ESP", "Espresso beans", "18.000"},
		{"DRINK-CAP", "Espresso beans", "18.000"},
		{"DRINK-CAP", "Whole milk", "180.000"},
		{"DRINK-TEA", "Black tea leaves", "3.000"},
		{"FOOD-CRO", "Croissants", "1.000"},
	} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO product_recipes (product_id, inventory_item_id, quantity)
			VALUES ($1, $2, $3)
			ON CONFLICT (product_id, inventory_item_id) DO NOTHING`,
			productIDs[recipe.sku], inventoryIDs[recipe.ingredient], recipe.quantity); err != nil {
			return fmt.Errorf("recipe %q/%q: %w", recipe.sku, recipe.ingredient, err)
		}
	}

	for _, stock := range []struct {
		ingredient string
		quantity   string
	}{
		{"Espresso beans", "5000.000"},
		{"Whole milk", "20000.000"},
		{"Black tea leaves", "1000.000"},
		{"Croissants", "24.000"},
	} {
		if err := seedOpeningStock(ctx, tx, inventoryIDs[stock.ingredient], stock.quantity); err != nil {
			return fmt.Errorf("opening stock %q: %w", stock.ingredient, err)
		}
	}

	for _, image := range productImages {
		if _, err := tx.ExecContext(ctx, `UPDATE products SET image_url = $1 WHERE sku = $2`, "/products/"+image.file, image.sku); err != nil {
			return fmt.Errorf("product image %q: %w", image.sku, err)
		}
	}
	return nil
}

// seedOpeningStock records the demo opening stock movement once.
func seedOpeningStock(ctx context.Context, tx *sql.Tx, inventoryID int64, quantity string) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM stock_movements
			WHERE inventory_item_id = $1 AND note = 'Demo opening stock'
		)`, inventoryID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO stock_movements (inventory_item_id, quantity_delta, reason, note)
		VALUES ($1, $2, 'purchase', 'Demo opening stock')`, inventoryID, quantity); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE inventory_items SET quantity = quantity + $2, updated_at = now() WHERE id = $1`, inventoryID, quantity)
	return err
}

// seedPeople inserts the demo accounts and assigns their roles.
func seedPeople(ctx context.Context, tx *sql.Tx) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}
	for _, user := range []struct {
		email       string
		displayName string
		role        string
	}{
		{"owner@coffee.local", "Olive Owner", "owner_admin"},
		{"manager@coffee.local", "Manny Manager", "manager"},
		{"cashier@coffee.local", "Cass Cashier", "cashier"},
		{"barista@coffee.local", "Bree Barista", "barista"},
		{"customer@coffee.local", "Cara Customer", "customer"},
	} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO users (email, password_hash, display_name)
			VALUES ($1, $2, $3)
			ON CONFLICT (email) DO NOTHING`, user.email, string(hash), user.displayName); err != nil {
			return fmt.Errorf("user %q: %w", user.email, err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT u.id, r.id FROM users u JOIN roles r ON r.name = $2
			WHERE u.email = $1
			ON CONFLICT (user_id, role_id) DO NOTHING`, user.email, user.role); err != nil {
			return fmt.Errorf("role for %q: %w", user.email, err)
		}
	}
	return nil
}
