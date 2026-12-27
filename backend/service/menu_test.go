package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// fakeMenuRepository is an in-memory test double for repository.MenuRepository.
type fakeMenuRepository struct {
	mu          sync.Mutex
	categories  map[int64]db.Category
	byName      map[string]int64
	products    map[int64]db.Product
	bySku       map[string]int64
	archived    map[int64]bool
	groups      map[int64]db.ModifierGroup
	groupByName map[string]int64
	modifiers   map[int64]db.Modifier
	nextID      int64
}

func newFakeMenuRepository() *fakeMenuRepository {
	return &fakeMenuRepository{
		categories:  map[int64]db.Category{},
		byName:      map[string]int64{},
		products:    map[int64]db.Product{},
		bySku:       map[string]int64{},
		archived:    map[int64]bool{},
		groups:      map[int64]db.ModifierGroup{},
		groupByName: map[string]int64{},
		modifiers:   map[int64]db.Modifier{},
	}
}

func (f *fakeMenuRepository) ListCategories(ctx context.Context) ([]db.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.Category, 0, len(f.categories))
	for _, c := range f.categories {
		if c.IsActive {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeMenuRepository) ListProducts(ctx context.Context, categoryID *int64) ([]db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.Product, 0)
	for _, p := range f.products {
		if p.IsArchived || !p.IsAvailable {
			continue
		}
		if categoryID != nil && (!p.CategoryID.Valid || p.CategoryID.Int64 != *categoryID) {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeMenuRepository) GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.products[productID]
	if !ok || p.IsArchived || !p.IsAvailable {
		return db.GetSellableProductRow{}, repository.ErrNotFound
	}
	return db.GetSellableProductRow{
		ID:          p.ID,
		CategoryID:  p.CategoryID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Sku:         p.Sku,
		IsAvailable: p.IsAvailable,
	}, nil
}

func (f *fakeMenuRepository) ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error) {
	return nil, nil
}

func (f *fakeMenuRepository) CreateCategory(ctx context.Context, params db.CreateCategoryParams) (db.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	c := db.Category{ID: f.nextID, Name: params.Name, Description: params.Description, SortOrder: params.SortOrder, IsActive: true}
	f.categories[c.ID] = c
	f.byName[c.Name] = c.ID
	return c, nil
}

func (f *fakeMenuRepository) GetCategoryByName(ctx context.Context, name string) (db.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byName[name]
	if !ok {
		return db.Category{}, repository.ErrNotFound
	}
	return f.categories[id], nil
}

func (f *fakeMenuRepository) CreateProduct(ctx context.Context, params db.CreateProductParams) (db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	p := db.Product{ID: f.nextID, CategoryID: params.CategoryID, Name: params.Name, Description: params.Description, Price: params.Price, Sku: params.Sku, IsAvailable: true}
	f.products[p.ID] = p
	if params.Sku.Valid {
		f.bySku[params.Sku.String] = p.ID
	}
	return db.Product{ID: p.ID, CategoryID: p.CategoryID, Name: p.Name, Description: p.Description, Price: p.Price, Sku: p.Sku, IsAvailable: p.IsAvailable}, nil
}

func (f *fakeMenuRepository) GetProductBySku(ctx context.Context, sku string) (db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.bySku[sku]
	if !ok {
		return db.Product{}, repository.ErrNotFound
	}
	return f.products[id], nil
}

func (f *fakeMenuRepository) GetProductByID(ctx context.Context, productID int64) (db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.products[productID]
	if !ok {
		return db.Product{}, repository.ErrNotFound
	}
	return p, nil
}

func (f *fakeMenuRepository) UpdateCategory(ctx context.Context, params db.UpdateCategoryParams) (db.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.categories[params.ID]
	if !ok {
		return db.Category{}, repository.ErrNotFound
	}
	c.Name = params.Name
	c.Description = params.Description
	c.SortOrder = params.SortOrder
	c.IsActive = params.IsActive
	f.categories[c.ID] = c
	delete(f.byName, c.Name)
	f.byName[c.Name] = c.ID
	return c, nil
}

func (f *fakeMenuRepository) UpdateProduct(ctx context.Context, params db.UpdateProductParams) (db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.products[params.ID]
	if !ok {
		return db.Product{}, repository.ErrNotFound
	}
	p.CategoryID = params.CategoryID
	p.Name = params.Name
	p.Description = params.Description
	p.Price = params.Price
	p.Sku = params.Sku
	p.IsAvailable = params.IsAvailable
	f.products[p.ID] = p
	return db.Product{ID: p.ID, CategoryID: p.CategoryID, Name: p.Name, Description: p.Description, Price: p.Price, Sku: p.Sku, IsAvailable: p.IsAvailable}, nil
}

func (f *fakeMenuRepository) ArchiveProduct(ctx context.Context, productID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.products[productID]; !ok {
		return nil
	}
	p := f.products[productID]
	p.IsArchived = true
	f.products[productID] = p
	return nil
}

func (f *fakeMenuRepository) RestoreProduct(ctx context.Context, productID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.products[productID]; !ok {
		return nil
	}
	p := f.products[productID]
	p.IsArchived = false
	f.products[productID] = p
	return nil
}

func (f *fakeMenuRepository) CreateModifierGroup(ctx context.Context, params db.CreateModifierGroupParams) (db.ModifierGroup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	g := db.ModifierGroup{ID: f.nextID, Name: params.Name, MinSelections: params.MinSelections, MaxSelections: params.MaxSelections, IsRequired: params.IsRequired, IsActive: true}
	f.groups[g.ID] = g
	f.groupByName[g.Name] = g.ID
	return g, nil
}

func (f *fakeMenuRepository) GetModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.groupByName[name]
	if !ok {
		return db.ModifierGroup{}, repository.ErrNotFound
	}
	return f.groups[id], nil
}

func (f *fakeMenuRepository) CreateModifier(ctx context.Context, params db.CreateModifierParams) (db.Modifier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	m := db.Modifier{ID: f.nextID, GroupID: params.GroupID, Name: params.Name, PriceDelta: params.PriceDelta, SortOrder: params.SortOrder}
	f.modifiers[m.ID] = m
	return m, nil
}

func (f *fakeMenuRepository) AttachModifierGroup(ctx context.Context, params db.AttachModifierGroupParams) error {
	return nil
}

func (f *fakeMenuRepository) SetProductImage(ctx context.Context, params db.SetProductImageParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.products[params.ID]; !ok {
		return repository.ErrNotFound
	}
	p := f.products[params.ID]
	p.ImageUrl = params.ImageUrl
	f.products[params.ID] = p
	return nil
}

func (f *fakeMenuRepository) UpdateModifierGroup(ctx context.Context, params db.UpdateModifierGroupParams) (db.ModifierGroup, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	g, ok := f.groups[params.ID]
	if !ok {
		return db.ModifierGroup{}, repository.ErrNotFound
	}
	g.Name = params.Name
	g.MinSelections = params.MinSelections
	g.MaxSelections = params.MaxSelections
	g.IsRequired = params.IsRequired
	g.IsActive = params.IsActive
	f.groups[g.ID] = g
	return g, nil
}

func (f *fakeMenuRepository) UpdateModifier(ctx context.Context, params db.UpdateModifierParams) (db.Modifier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.modifiers[params.ID]
	if !ok {
		return db.Modifier{}, repository.ErrNotFound
	}
	m.Name = params.Name
	m.PriceDelta = params.PriceDelta
	m.SortOrder = params.SortOrder
	m.IsAvailable = params.IsAvailable
	f.modifiers[m.ID] = m
	return m, nil
}

func (f *fakeMenuRepository) UpdateModifierWithAudit(ctx context.Context, params db.UpdateModifierParams, audit db.CreateAuditLogParams) (db.Modifier, error) {
	return f.UpdateModifier(ctx, params)
}

func (f *fakeMenuRepository) GetModifierByID(ctx context.Context, id int64) (db.Modifier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.modifiers[id]
	if !ok {
		return db.Modifier{}, repository.ErrNotFound
	}
	return m, nil
}

func (f *fakeMenuRepository) DetachModifierGroup(ctx context.Context, params db.DetachModifierGroupParams) error {
	return nil
}

func menuPrincipalWith(roles []string, perms []string) utils.Principal {
	return utils.NewPrincipal(1, roles, perms)
}

func menuCtxWith(roles, perms []string) context.Context {
	return utils.WithPrincipal(context.Background(), menuPrincipalWith(roles, perms))
}

func newMenuService(repo repository.MenuRepository) *menuService {
	return &menuService{repository: repo}
}

func requireManageCtx(t *testing.T) context.Context {
	t.Helper()
	return menuCtxWith([]string{"admin"}, []string{"product.manage"})
}

func noPermsCtx(t *testing.T) context.Context {
	t.Helper()
	return menuCtxWith([]string{"cashier"}, []string{"product.read"})
}

func anonymousCtx() context.Context {
	return context.Background()
}

func TestCreateCategoryAcceptsValidInput(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	cat, err := svc.CreateCategory(requireManageCtx(t), "Espresso", "Espresso drinks", 1)
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	if cat.Name != "Espresso" || cat.SortOrder != 1 || !cat.IsActive {
		t.Errorf("category = %+v", cat)
	}
	if _, err := svc.CreateCategory(requireManageCtx(t), "Espresso", "", 1); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate category: expected ErrConflict, got %v", err)
	}
	if _, err := svc.CreateCategory(requireManageCtx(t), "   ", "", 1); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("blank name: expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateCategoryRejectsUnauthenticated(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	if _, err := svc.CreateCategory(anonymousCtx(), "Espresso", "", 1); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("unauthenticated: expected ErrUnauthenticated, got %v", err)
	}
}

func TestCreateCategoryRejectsNonAdmin(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	if _, err := svc.CreateCategory(noPermsCtx(t), "Espresso", "", 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier: expected ErrForbidden, got %v", err)
	}
}

func TestUpdateCategoryAcceptsValidInput(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	// Seed a second category so renaming onto it triggers a conflict.
	if _, err := svc.CreateCategory(requireManageCtx(t), "Espresso", "Espresso drinks", 1); err != nil {
		t.Fatalf("seed Espresso: %v", err)
	}
	created, err := svc.CreateCategory(requireManageCtx(t), "Tea", "Tea drinks", 2)
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	updated, err := svc.UpdateCategory(requireManageCtx(t), created.ID, "Tea & Infusions", "All teas", 5, true)
	if err != nil {
		t.Fatalf("UpdateCategory: %v", err)
	}
	if updated.Name != "Tea & Infusions" || updated.SortOrder != 5 || !updated.IsActive {
		t.Errorf("updated = %+v", updated)
	}
	if _, err := svc.UpdateCategory(requireManageCtx(t), created.ID, "", "", 0, false); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("blank name: expected ErrInvalidInput, got %v", err)
	}
	// Renaming onto an existing category is a conflict.
	if _, err := svc.UpdateCategory(requireManageCtx(t), created.ID, "Espresso", "", 0, false); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate name: expected ErrConflict, got %v", err)
	}
	if _, err := svc.UpdateCategory(requireManageCtx(t), 9999, "X", "", 0, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: expected ErrNotFound, got %v", err)
	}
}

func TestCreateProductAcceptsValidInput(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	prod, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso", Description: "Double shot", Price: "2.50", SKU: "DRINK-ESP",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if prod.Name != "Espresso" || prod.Price != "2.50" || prod.Sku.String != "DRINK-ESP" {
		t.Errorf("product = %+v", prod)
	}
	// Duplicate SKU rejected.
	if _, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso 2", Description: "", Price: "3.00", SKU: "DRINK-ESP",
	}); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate SKU: expected ErrConflict, got %v", err)
	}
	// Blank name rejected.
	if _, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "", Description: "", Price: "1.00", SKU: "X",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("blank name: expected ErrInvalidInput, got %v", err)
	}
	// Invalid price rejected.
	if _, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "X", Description: "", Price: "not-money", SKU: "Y",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("bad price: expected ErrInvalidInput, got %v", err)
	}
}

func TestUpdateProductAcceptsValidInput(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	created, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso", Description: "Double shot", Price: "2.50", SKU: "DRINK-ESP",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	updated, err := svc.UpdateProduct(requireManageCtx(t), created.ID, UpdateProductInput{
		Name: "Espresso", Description: "Single shot", Price: "2.75", SKU: "DRINK-ESP", IsAvailable: true,
	})
	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}
	if updated.Description != "Single shot" || updated.Price != "2.75" || !updated.IsAvailable {
		t.Errorf("updated = %+v", updated)
	}
	// Duplicate SKU on another product rejected.
	if _, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Tea", Description: "", Price: "2.00", SKU: "DRINK-TEA",
	}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if _, err := svc.UpdateProduct(requireManageCtx(t), created.ID, UpdateProductInput{
		Name: "X", Description: "", Price: "1.00", SKU: "DRINK-TEA", IsAvailable: true,
	}); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate SKU: expected ErrConflict, got %v", err)
	}
	// Invalid price rejected.
	if _, err := svc.UpdateProduct(requireManageCtx(t), created.ID, UpdateProductInput{
		Name: "X", Description: "", Price: "-1.00", SKU: "DRINK-X", IsAvailable: true,
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("negative price: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.UpdateProduct(requireManageCtx(t), 9999, UpdateProductInput{
		Name: "X", Description: "", Price: "1.00", SKU: "DRINK-X", IsAvailable: true,
	}); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: expected ErrNotFound, got %v", err)
	}
}

func TestArchiveAndRestoreProduct(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	created, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso", Description: "", Price: "2.50", SKU: "DRINK-ESP",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	archived, err := svc.ArchiveProduct(requireManageCtx(t), created.ID)
	if err != nil {
		t.Fatalf("ArchiveProduct: %v", err)
	}
	if !archived.IsArchived {
		t.Errorf("expected archived product")
	}
	restored, err := svc.RestoreProduct(requireManageCtx(t), created.ID)
	if err != nil {
		t.Fatalf("RestoreProduct: %v", err)
	}
	if restored.IsArchived {
		t.Errorf("expected unarchived product")
	}
	if _, err := svc.ArchiveProduct(requireManageCtx(t), 9999); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing archive: expected ErrNotFound, got %v", err)
	}
	if _, err := svc.RestoreProduct(requireManageCtx(t), 9999); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing restore: expected ErrNotFound, got %v", err)
	}
}

func TestCreateModifierGroupBounds(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	group, err := svc.CreateModifierGroup(requireManageCtx(t), "Milk", 0, 1, false)
	if err != nil {
		t.Fatalf("CreateModifierGroup: %v", err)
	}
	if group.MinSelections != 0 || group.MaxSelections != 1 || group.IsRequired {
		t.Errorf("group = %+v", group)
	}
	// required => min >= 1
	if _, err := svc.CreateModifierGroup(requireManageCtx(t), "Req", 0, 2, true); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("required min=0: expected ErrInvalidInput, got %v", err)
	}
	// min > max rejected.
	if _, err := svc.CreateModifierGroup(requireManageCtx(t), "Bad", 3, 2, false); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("min>max: expected ErrInvalidInput, got %v", err)
	}
	// blank name rejected.
	if _, err := svc.CreateModifierGroup(requireManageCtx(t), "   ", 0, 1, false); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("blank name: expected ErrInvalidInput, got %v", err)
	}
	// duplicate name rejected.
	if _, err := svc.CreateModifierGroup(requireManageCtx(t), "Milk", 0, 1, false); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate: expected ErrConflict, got %v", err)
	}
}

func TestUpdateModifierGroupBounds(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	created, err := svc.CreateModifierGroup(requireManageCtx(t), "Milk", 0, 1, false)
	if err != nil {
		t.Fatalf("CreateModifierGroup: %v", err)
	}
	updated, err := svc.UpdateModifierGroup(requireManageCtx(t), created.ID, "Milk Choice", 1, 2, true, true)
	if err != nil {
		t.Fatalf("UpdateModifierGroup: %v", err)
	}
	if updated.MinSelections != 1 || updated.MaxSelections != 2 || !updated.IsRequired || !updated.IsActive {
		t.Errorf("updated = %+v", updated)
	}
	if _, err := svc.UpdateModifierGroup(requireManageCtx(t), created.ID, "X", 3, 2, false, true); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("min>max: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.UpdateModifierGroup(requireManageCtx(t), 9999, "X", 0, 1, false, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: expected ErrNotFound, got %v", err)
	}
}

func TestAddAndUpdateModifier(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	group, err := svc.CreateModifierGroup(requireManageCtx(t), "Milk", 0, 1, false)
	if err != nil {
		t.Fatalf("CreateModifierGroup: %v", err)
	}
	mod, err := svc.AddModifier(requireManageCtx(t), group.ID, "Oat milk", "0.75", 1)
	if err != nil {
		t.Fatalf("AddModifier: %v", err)
	}
	if mod.Name != "Oat milk" || mod.PriceDelta != "0.75" || mod.GroupID != group.ID {
		t.Errorf("modifier = %+v", mod)
	}
	updated, err := svc.UpdateModifier(requireManageCtx(t), mod.ID, "Oat milk", "1.00", 2, true)
	if err != nil {
		t.Fatalf("UpdateModifier: %v", err)
	}
	if updated.PriceDelta != "1.00" || updated.SortOrder != 2 || !updated.IsAvailable {
		t.Errorf("updated = %+v", updated)
	}
	// bad price delta rejected.
	if _, err := svc.UpdateModifier(requireManageCtx(t), mod.ID, "X", "not-money", 2, true); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("bad delta: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.UpdateModifier(requireManageCtx(t), 9999, "X", "1.00", 2, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: expected ErrNotFound, got %v", err)
	}
}

func TestSetProductImage(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	created, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso", Description: "", Price: "2.50", SKU: "DRINK-ESP",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if err := svc.SetProductImage(requireManageCtx(t), created.ID, "/products/espresso.jpg"); err != nil {
		t.Fatalf("SetProductImage: %v", err)
	}
	if err := svc.SetProductImage(requireManageCtx(t), 9999, "/products/x.jpg"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: expected ErrNotFound, got %v", err)
	}
}

func TestAttachAndDetachModifierGroup(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	created, err := svc.CreateProduct(requireManageCtx(t), CreateProductInput{
		Name: "Espresso", Description: "", Price: "2.50", SKU: "DRINK-ESP",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	group, err := svc.CreateModifierGroup(requireManageCtx(t), "Milk", 0, 1, false)
	if err != nil {
		t.Fatalf("CreateModifierGroup: %v", err)
	}
	if err := svc.AttachModifierGroup(requireManageCtx(t), created.ID, group.ID, 1); err != nil {
		t.Fatalf("AttachModifierGroup: %v", err)
	}
	if err := svc.DetachModifierGroup(requireManageCtx(t), created.ID, group.ID); err != nil {
		t.Fatalf("DetachModifierGroup: %v", err)
	}
}

// --- MenuRepository methods added for category lifecycle and staff listings ---

func (f *fakeMenuRepository) ListAllCategories(ctx context.Context) ([]db.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	categories := make([]db.Category, 0, len(f.categories))
	for _, category := range f.categories {
		categories = append(categories, category)
	}
	return categories, nil
}

func (f *fakeMenuRepository) ArchiveCategory(ctx context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	category, ok := f.categories[id]
	if !ok {
		return repository.ErrNotFound
	}
	category.IsArchived = true
	category.IsActive = false
	f.categories[id] = category
	return nil
}

func (f *fakeMenuRepository) RestoreCategory(ctx context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	category, ok := f.categories[id]
	if !ok {
		return repository.ErrNotFound
	}
	category.IsArchived = false
	f.categories[id] = category
	return nil
}

func (f *fakeMenuRepository) ListStaffProducts(ctx context.Context) ([]db.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	products := make([]db.Product, 0, len(f.products))
	for _, product := range f.products {
		products = append(products, product)
	}
	return products, nil
}

func TestArchiveAndRestoreCategory(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	ctx := requireManageCtx(t)

	created, err := svc.CreateCategory(ctx, "Pastries", "", 1)
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	archived, err := svc.ArchiveCategory(ctx, created.ID)
	if err != nil {
		t.Fatalf("ArchiveCategory: %v", err)
	}
	if !archived.IsArchived || archived.IsActive {
		t.Errorf("archived = %+v, want archived and inactive", archived)
	}
	active, err := svc.Categories(context.Background(), false, 0, 0)
	if err != nil {
		t.Fatalf("Categories: %v", err)
	}
	for _, category := range active {
		if category.ID == created.ID {
			t.Errorf("archived category still listed in the public catalog")
		}
	}
	all, err := svc.Categories(ctx, true, 0, 0)
	if err != nil {
		t.Fatalf("Categories(includeInactive): %v", err)
	}
	found := false
	for _, category := range all {
		if category.ID == created.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("archived category missing from the admin listing")
	}
	restored, err := svc.RestoreCategory(ctx, created.ID)
	if err != nil {
		t.Fatalf("RestoreCategory: %v", err)
	}
	if restored.IsArchived {
		t.Errorf("restored category is still archived")
	}
}

func TestProductsIncludeUnavailableRequiresStaff(t *testing.T) {
	repo := newFakeMenuRepository()
	svc := newMenuService(repo)
	if _, err := svc.Products(context.Background(), nil, true, 0, 0); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("anonymous: expected ErrUnauthenticated, got %v", err)
	}
	customer := ctxWithPrincipal(principal(9, []string{"customer"}, []string{"product.read"}))
	if _, err := svc.Products(customer, nil, true, 0, 0); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer: expected ErrForbidden, got %v", err)
	}
	staff := ctxWithPrincipal(principal(2, []string{"barista"}, []string{"product.read"}))
	if _, err := svc.Products(staff, nil, true, 0, 0); err != nil {
		t.Errorf("barista: unexpected error %v", err)
	}
}

// --- Audited catalog mutations ---

func (f *fakeMenuRepository) CreateProductWithAudit(ctx context.Context, params db.CreateProductParams, audit db.CreateAuditLogParams) (db.Product, error) {
	return f.CreateProduct(ctx, params)
}

func (f *fakeMenuRepository) UpdateProductWithAudit(ctx context.Context, params db.UpdateProductParams, audit db.CreateAuditLogParams) (db.Product, error) {
	return f.UpdateProduct(ctx, params)
}

func (f *fakeMenuRepository) ArchiveProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error {
	return f.ArchiveProduct(ctx, id)
}

func (f *fakeMenuRepository) RestoreProductWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) error {
	return f.RestoreProduct(ctx, id)
}

func TestPaginateBounds(t *testing.T) {
	rows := []int{1, 2, 3, 4, 5}
	if got := paginate(rows, 2, 1); len(got) != 2 || got[0] != 2 {
		t.Errorf("paginate(2,1) = %v, want [2 3]", got)
	}
	if got := paginate(rows, 0, 0); len(got) != 5 {
		t.Errorf("default page = %v, want all rows", got)
	}
	if got := paginate(rows, 2, 10); len(got) != 0 {
		t.Errorf("out-of-range page = %v, want empty", got)
	}
	if got := paginate(rows, 2, -1); len(got) != 2 || got[0] != 1 {
		t.Errorf("negative offset = %v, want first page", got)
	}
}

func (f *fakeMenuRepository) SetProductImageWithAudit(ctx context.Context, params db.SetProductImageParams, audit db.CreateAuditLogParams) error {
	return f.SetProductImage(ctx, params)
}

// Covers BR-CAT-01: prices and modifier deltas are non-negative with at most
// two decimal places.
func TestProductAndModifierPricesAreValidated(t *testing.T) {
	menu := NewMenuService(newFakeMenuRepository())
	ctx := adminPrincipal()
	if _, err := menu.CreateProduct(ctx, CreateProductInput{Name: "X", SKU: "X-1", Price: "-1.00"}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("negative price: expected ErrInvalidInput, got %v", err)
	}
	if _, err := menu.CreateProduct(ctx, CreateProductInput{Name: "X", SKU: "X-1", Price: "1.234"}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("three decimals: expected ErrInvalidInput, got %v", err)
	}
	if _, err := menu.AddModifier(ctx, 1, "Oat", "-0.50", 0); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("negative modifier delta: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-CAT-02: only active, available, non-archived products in an active
// category can be ordered.
func TestUnsellableProductsCannotBeOrdered(t *testing.T) {
	repo := newFakeOrderRepository()
	svc := NewOrderService(repo, nil)
	ctx := staffPrincipal()
	// Unknown/archived/unavailable product: not sellable.
	if _, err := svc.PlaceOrder(ctx, placeOrderInput()); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unavailable product: expected ErrInvalidInput, got %v", err)
	}
	repo.products[1] = sellableProduct("5.00")
	if _, err := svc.PlaceOrder(ctx, placeOrderInput()); err != nil {
		t.Errorf("sellable product: %v", err)
	}
}

// Covers BR-CAT-06: a modifier selection must belong to the product's attached
// groups and satisfy each group's min/max/required constraints.
func TestModifierSelectionsMustMatchAttachedGroups(t *testing.T) {
	groups := []ModifierGroupView{{
		ID: 1, Name: "Size", MinSelections: 1, MaxSelections: 1, IsRequired: true,
		Options: []db.Modifier{{ID: 10, Name: "Large", PriceDelta: "1.00"}},
	}}
	if _, _, err := priceModifiers(groups, []int64{10}); err != nil {
		t.Errorf("valid selection: %v", err)
	}
	if _, _, err := priceModifiers(groups, nil); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("missing required: expected ErrInvalidInput, got %v", err)
	}
	if _, _, err := priceModifiers(groups, []int64{99}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unknown modifier: expected ErrInvalidInput, got %v", err)
	}
	if _, _, err := priceModifiers(groups, []int64{10, 10}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("duplicate modifier: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-CAT-08: price changes affect only new orders.
func TestCatalogPriceChangesDoNotRewriteOrders(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = sellableProduct("5.00")
	svc := NewOrderService(repo, nil)
	ctx := staffPrincipal()
	created, err := svc.PlaceOrder(ctx, placeOrderInput())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	// The catalog price changes afterwards.
	repo.products[1] = sellableProduct("9.00")
	loaded, err := svc.GetOrder(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if loaded.Subtotal != "5.00" {
		t.Errorf("order subtotal = %s, want the snapshotted 5.00", loaded.Subtotal)
	}
	if len(loaded.Items) != 1 || loaded.Items[0].UnitPrice != "5.00" {
		t.Errorf("items = %+v, want the snapshotted unit price", loaded.Items)
	}
}
