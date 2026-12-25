package resolver

import (
	"database/sql"
	"os"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/service"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("ID_SECRET", "test-id-secret")
	os.Exit(m.Run())
}

func TestGraphCategoryMapsAllFields(t *testing.T) {
	category := db.Category{ID: 7, Name: "Coffee", Description: "Espresso drinks", SortOrder: 1, IsActive: true}
	got := graphCategory(category)
	if got.ID != graphID(7) || got.Name != "Coffee" || got.Description != "Espresso drinks" || got.SortOrder != 1 || !got.IsActive {
		t.Errorf("category = %+v", got)
	}
}

func TestGraphProductFromDBMapsAllFields(t *testing.T) {
	product := db.Product{
		ID:          3,
		CategoryID:  sql.NullInt64{Int64: 2, Valid: true},
		Name:        "Espresso",
		Description: "Double shot",
		Price:       "2.50",
		Sku:         sql.NullString{String: "DRINK-ESP", Valid: true},
		ImageUrl:    "/products/espresso.jpg",
		IsAvailable: true,
		IsArchived:  false,
	}
	got := graphProductFromDB(product)
	if got.ID != graphID(3) || *got.CategoryID != graphID(2) || got.Name != "Espresso" || got.Description != "Double shot" ||
		got.Price != "2.50" || *got.Sku != "DRINK-ESP" || got.ImageURL != "/products/espresso.jpg" ||
		!got.IsAvailable || got.IsArchived {
		t.Errorf("product = %+v", got)
	}
	if len(got.ModifierGroups) != 0 {
		t.Errorf("expected no modifier groups, got %d", len(got.ModifierGroups))
	}
}

func TestGraphProductFromDBNullCategoryAndSku(t *testing.T) {
	product := db.Product{
		ID:          4,
		CategoryID:  sql.NullInt64{},
		Name:        "Tea",
		Description: "",
		Price:       "2.00",
		Sku:         sql.NullString{},
		ImageUrl:    "",
		IsAvailable: true,
		IsArchived:  false,
	}
	got := graphProductFromDB(product)
	if got.CategoryID != nil || got.Sku != nil {
		t.Errorf("expected nil categoryId and sku, got %+v / %+v", got.CategoryID, got.Sku)
	}
}

func TestGraphProductMapsViewWithGroups(t *testing.T) {
	view := service.ProductView{
		Product: db.Product{ID: 1, Name: "Cappuccino", Price: "3.75", IsAvailable: true, IsArchived: false},
		Groups: []service.ModifierGroupView{
			{
				ID:            5,
				Name:          "Milk",
				MinSelections: 0,
				MaxSelections: 1,
				IsRequired:    false,
				SortOrder:     1,
				Options: []db.Modifier{
					{ID: 10, GroupID: 5, Name: "Oat milk", PriceDelta: "0.75", SortOrder: 2},
				},
			},
		},
	}
	got := graphProduct(view)
	if got.ID != graphID(1) || got.Name != "Cappuccino" || got.Price != "3.75" {
		t.Errorf("product = %+v", got)
	}
	if len(got.ModifierGroups) != 1 {
		t.Fatalf("expected 1 modifier group, got %d", len(got.ModifierGroups))
	}
	group := got.ModifierGroups[0]
	if group.ID != graphID(5) || group.Name != "Milk" || group.MinSelections != 0 || group.MaxSelections != 1 || group.IsRequired {
		t.Errorf("group = %+v", group)
	}
	if len(group.Modifiers) != 1 || group.Modifiers[0].ID != graphID(10) || group.Modifiers[0].Name != "Oat milk" || group.Modifiers[0].PriceDelta != "0.75" {
		t.Errorf("modifier = %+v", group.Modifiers)
	}
}

func TestGraphModifierGroupAndModifier(t *testing.T) {
	group := db.ModifierGroup{ID: 2, Name: "Size", MinSelections: 1, MaxSelections: 1, IsRequired: true}
	got := graphModifierGroup(group)
	if got.ID != graphID(2) || got.Name != "Size" || got.MinSelections != 1 || got.MaxSelections != 1 || !got.IsRequired || got.SortOrder != 0 {
		t.Errorf("group = %+v", got)
	}
	if len(got.Modifiers) != 0 {
		t.Errorf("expected no modifiers, got %d", len(got.Modifiers))
	}

	modifier := db.Modifier{ID: 9, GroupID: 2, Name: "Large", PriceDelta: "1.00", SortOrder: 1}
	gotMod := graphModifier(modifier)
	if gotMod.ID != graphID(9) || gotMod.Name != "Large" || gotMod.PriceDelta != "1.00" || gotMod.SortOrder != 1 {
		t.Errorf("modifier = %+v", gotMod)
	}
}
