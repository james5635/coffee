package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/storage"
	"github.com/james5635/coffee/backend/utils"
)

const demoPassword = "password123"

// Seed inserts the demo dataset through the service layer.
func Seed(ctx context.Context, conn *sql.DB, objects *storage.Store) error {
	store, err := repository.NewPostgres(conn)
	if err != nil {
		return err
	}

	authService := service.NewAuthService(store, "seed-secret", "seed", "seed")
	// The seeder runs as a real account so audit entries have a valid actor.
	seedUser, err := authService.Register(ctx, service.RegisterInput{
		Email: "admin@coffee.local", Password: demoPassword, DisplayName: "Ada Admin",
	})
	if err != nil && !errors.Is(err, service.ErrConflict) {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	if seedUser.ID == 0 {
		seedUser, err = store.GetUserByEmail(ctx, "admin@coffee.local")
		if err != nil {
			return fmt.Errorf("load bootstrap admin: %w", err)
		}
	}
	ctx = withSeedPrincipal(ctx, seedUser.ID)

	menuService := service.NewMenuService(store)
	inventoryService := service.NewInventoryService(store)
	orderService := service.NewOrderService(store, inventoryService)
	settingsService := service.NewSettingsService(store)

	if _, err := settingsService.Ensure(ctx, service.ShopSettingsInput{
		Name: "Coffee Shop", Currency: "USD", Timezone: "Asia/Phnom_Penh", TaxRate: "0",
		PaymentMethods: []string{"cash", "qr"},
	}); err != nil {
		return err
	}
	if err := seedUsers(ctx, authService); err != nil {
		return err
	}
	categoryIDs, err := seedCategories(ctx, menuService)
	if err != nil {
		return err
	}
	productIDs, err := seedProducts(ctx, menuService, categoryIDs)
	if err != nil {
		return err
	}
	if err := seedModifiers(ctx, menuService, productIDs); err != nil {
		return err
	}
	if err := seedInventory(ctx, inventoryService, productIDs); err != nil {
		return err
	}
	if err := seedProductImages(ctx, menuService, objects, productIDs); err != nil {
		return err
	}
	if objects != nil {
		loginScreenService := service.NewLoginScreenService(store, service.NewMediaService(objects))
		if err := seedLoginScreenImages(ctx, loginScreenService); err != nil {
			return err
		}
	}
	return orderService.ImportReportDemo(ctx)
}

// withSeedPrincipal grants the seeding process the permissions of an admin.
func withSeedPrincipal(ctx context.Context, userID int64) context.Context {
	principal := utils.NewPrincipal(userID, []string{"admin"}, []string{
		"user.manage", "product.manage", "inventory.manage",
		"settings.read", "settings.manage", "report.sales.read",
		"order.create", "order.update_status", "order.cancel",
		"order.read.all", "order.read.preparation_queue",
		"payment.accept", "payment.refund", "login_screen.manage",
	})
	return utils.WithPrincipal(ctx, principal)
}

func seedUsers(ctx context.Context, authService service.AuthService) error {
	// ensureRole repairs accounts left behind by earlier seeds: an existing
	// account keeps exactly the demo role (BR-GEN-02).
	ensureRole := func(email, role string) error {
		users, err := authService.ListUsers(ctx, email, 50, 0)
		if err != nil {
			return err
		}
		for _, user := range users {
			if !strings.EqualFold(user.Email, email) {
				continue
			}
			if user.Role == role {
				return nil
			}
			_, err := authService.SetUserRole(ctx, user.ID, role)
			return err
		}
		return nil
	}
	if _, err := authService.Register(ctx, service.RegisterInput{
		Email: "customer@coffee.local", Password: demoPassword, DisplayName: "Cara Customer",
	}); err != nil && !errors.Is(err, service.ErrConflict) {
		return fmt.Errorf("customer account: %w", err)
	}
	if err := ensureRole("customer@coffee.local", "customer"); err != nil {
		return fmt.Errorf("customer role: %w", err)
	}
	for _, staff := range []struct {
		email       string
		displayName string
		role        string
	}{
		{"admin@coffee.local", "Ada Admin", "admin"},
		{"cashier@coffee.local", "Cass Cashier", "cashier"},
		{"barista@coffee.local", "Bree Barista", "barista"},
	} {
		_, err := authService.CreateStaffUser(ctx, service.CreateStaffInput{
			RegisterInput: service.RegisterInput{
				Email: staff.email, Password: demoPassword, DisplayName: staff.displayName,
			},
			Role: staff.role,
		})
		if err != nil && !errors.Is(err, service.ErrConflict) {
			return fmt.Errorf("staff account %q: %w", staff.email, err)
		}
		if err := ensureRole(staff.email, staff.role); err != nil {
			return fmt.Errorf("staff role %q: %w", staff.email, err)
		}
	}
	return nil
}

func seedCategories(ctx context.Context, menuService service.MenuService) (map[string]int64, error) {
	ids := make(map[string]int64)
	for _, category := range []struct {
		name        string
		description string
		sortOrder   int32
	}{
		{"Coffee", "Espresso and brewed coffee", 1},
		{"Tea", "Tea and other non-coffee drinks", 2},
		{"Pastries", "Fresh pastries", 3},
	} {
		created, err := menuService.CreateCategory(ctx, category.name, category.description, category.sortOrder)
		if errors.Is(err, service.ErrConflict) {
			created, err = menuService.CategoryByName(ctx, category.name)
		}
		if err != nil {
			return nil, fmt.Errorf("category %q: %w", category.name, err)
		}
		ids[category.name] = created.ID
	}
	return ids, nil
}

func seedProducts(ctx context.Context, menuService service.MenuService, categoryIDs map[string]int64) (map[string]int64, error) {
	ids := make(map[string]int64)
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
		categoryID := categoryIDs[product.category]
		created, err := menuService.CreateProduct(ctx, service.CreateProductInput{
			CategoryID: &categoryID, Name: product.name, Description: product.description,
			Price: product.price, SKU: product.sku, IsAvailable: true,
		})
		if errors.Is(err, service.ErrConflict) {
			existing, lookupErr := menuService.ProductBySku(ctx, product.sku)
			if lookupErr != nil {
				return nil, fmt.Errorf("product %q: %w", product.sku, lookupErr)
			}
			ids[product.sku] = existing.ID
			// Older seeds created products as unavailable; make them visible
			// in the public catalog on re-seed without overwriting other edits.
			if !existing.IsAvailable {
				var existingCategoryID *int64
				if existing.CategoryID.Valid {
					existingCategoryID = &existing.CategoryID.Int64
				}
				sku := existing.Sku.String
				if _, updateErr := menuService.UpdateProduct(ctx, existing.ID, service.UpdateProductInput{
					CategoryID: existingCategoryID, Name: existing.Name, Description: existing.Description,
					Price: existing.Price, SKU: sku, IsAvailable: true,
				}); updateErr != nil {
					return nil, fmt.Errorf("make product %q available: %w", product.sku, updateErr)
				}
			}
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("product %q: %w", product.sku, err)
		}
		ids[product.sku] = created.ID
	}
	return ids, nil
}

func seedModifiers(ctx context.Context, menuService service.MenuService, productIDs map[string]int64) error {
	group, err := menuService.CreateModifierGroup(ctx, "Milk choice", 0, 1, false)
	if errors.Is(err, service.ErrConflict) {
		group, err = menuService.ModifierGroupByName(ctx, "Milk choice")
	}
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
		if _, err := menuService.AddModifier(ctx, group.ID, modifier.name, modifier.priceDelta, modifier.sortOrder); err != nil {
			return fmt.Errorf("modifier %q: %w", modifier.name, err)
		}
	}
	if err := menuService.AttachModifierGroup(ctx, productIDs["DRINK-CAP"], group.ID, 1); err != nil {
		return fmt.Errorf("attach modifier group: %w", err)
	}
	return nil
}

func seedInventory(ctx context.Context, inventoryService service.InventoryService, productIDs map[string]int64) error {
	supplier, err := inventoryService.SupplierByName(ctx, "House Roaster")
	if errors.Is(err, service.ErrNotFound) {
		supplier, err = inventoryService.CreateSupplier(ctx, "House Roaster", stringPointer("Demo supplier"))
	}
	if err != nil {
		return fmt.Errorf("supplier: %w", err)
	}

	itemIDs := make(map[string]int64)
	for _, item := range []struct {
		name         string
		unit         string
		lowThreshold string
		unitCost     string
	}{
		{"Espresso beans", "g", "500.00", "0.0250"},
		{"Whole milk", "ml", "2000.00", "0.0015"},
		{"Black tea leaves", "g", "200.00", "0.0180"},
		{"Croissants", "each", "6.00", "1.1000"},
	} {
		existing, err := inventoryService.ItemByName(ctx, item.name)
		if err == nil {
			itemIDs[item.name] = existing.ID
			continue
		}
		if !errors.Is(err, service.ErrNotFound) {
			return fmt.Errorf("inventory item %q: %w", item.name, err)
		}
		created, err := inventoryService.CreateItem(ctx, service.CreateInventoryItemInput{
			Name: item.name, Unit: item.unit, LowStockThreshold: item.lowThreshold,
			UnitCost: item.unitCost, SupplierID: &supplier.ID,
		})
		if err != nil {
			return fmt.Errorf("inventory item %q: %w", item.name, err)
		}
		itemIDs[item.name] = created.ID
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
		exists, err := inventoryService.StockMovementExists(ctx, itemIDs[stock.ingredient], "Demo opening stock")
		if err != nil {
			return fmt.Errorf("opening stock %q: %w", stock.ingredient, err)
		}
		if exists {
			continue
		}
		if _, err := inventoryService.AddStock(ctx, itemIDs[stock.ingredient], stock.quantity, "purchase", "Demo opening stock"); err != nil {
			return fmt.Errorf("opening stock %q: %w", stock.ingredient, err)
		}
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
		if err := inventoryService.CreateRecipe(ctx, productIDs[recipe.sku], itemIDs[recipe.ingredient], recipe.quantity, "1", ""); err != nil {
			return fmt.Errorf("recipe %q/%q: %w", recipe.sku, recipe.ingredient, err)
		}
	}
	return nil
}

// seedProductImages updates product image paths and uploads the images when
// object storage is configured.
func seedProductImages(ctx context.Context, menuService service.MenuService, objects *storage.Store, productIDs map[string]int64) error {
	if objects != nil {
		if err := objects.EnsureBucket(ctx); err != nil {
			return err
		}
	}
	for _, image := range productImages {
		if err := menuService.SetProductImage(ctx, productIDs[image.sku], "/products/"+image.file); err != nil {
			return fmt.Errorf("product image %q: %w", image.sku, err)
		}
	}
	if objects == nil {
		return nil
	}
	return syncImages(ctx, objects)
}

// seedLoginScreenImages uploads the bundled login-screen photos once; later
// seeds keep the existing rows so admin choices are preserved.
func seedLoginScreenImages(ctx context.Context, loginScreenService service.LoginScreenService) error {
	existing, err := loginScreenService.List(ctx)
	if err != nil {
		return fmt.Errorf("list login-screen images: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}
	return syncLoginScreenImages(ctx, loginScreenService, loginScreenImages)
}

func stringPointer(value string) *string { return &value }
