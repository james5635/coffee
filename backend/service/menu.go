package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// CreateProductInput is the admin payload for a new product.
type CreateProductInput struct {
	CategoryID  *int64
	Name        string
	Description string
	Price       string
	SKU         string
	IsAvailable bool
}

type menuService struct {
	repository repository.MenuRepository
}

func NewMenuService(repo repository.MenuRepository) MenuService {
	return &menuService{repository: repo}
}

func productSummary(p db.Product) string {
	return fmt.Sprintf("name=%s price=%s sku=%s available=%v archived=%v", p.Name, p.Price, p.Sku.String, p.IsAvailable, p.IsArchived)
}

func categorySummary(c db.Category) string {
	return fmt.Sprintf("name=%s active=%v archived=%v", c.Name, c.IsActive, c.IsArchived)
}

func (s *menuService) Categories(ctx context.Context, includeInactive bool, pageSize, pageOffset int32) ([]db.Category, error) {
	var categories []db.Category
	var err error
	if includeInactive {
		if err := s.requireManage(ctx); err != nil {
			return nil, err
		}
		categories, err = s.repository.ListAllCategories(ctx)
	} else {
		categories, err = s.repository.ListCategories(ctx)
	}
	if err != nil {
		return nil, err
	}
	return paginate(categories, pageSize, pageOffset), nil
}

func (s *menuService) Products(ctx context.Context, categoryID *int64, includeUnavailable bool, pageSize, pageOffset int32) ([]ProductView, error) {
	var products []db.Product
	var err error
	if includeUnavailable {
		principal, principalErr := principalFor(ctx)
		if principalErr != nil {
			return nil, principalErr
		}
		if err := requirePermission(principal, "product.read"); err != nil {
			return nil, err
		}
		if !isStaff(principal) {
			return nil, ErrForbidden
		}
		products, err = s.repository.ListStaffProducts(ctx)
		if categoryID != nil {
			filtered := make([]db.Product, 0, len(products))
			for _, product := range products {
				if product.CategoryID.Valid && product.CategoryID.Int64 == *categoryID {
					filtered = append(filtered, product)
				}
			}
			products = filtered
		}
	} else {
		products, err = s.repository.ListProducts(ctx, categoryID)
	}
	if err != nil {
		return nil, err
	}
	products = paginate(products, pageSize, pageOffset)
	views := make([]ProductView, 0, len(products))
	for _, product := range products {
		groups, err := s.productGroups(ctx, product.ID)
		if err != nil {
			return nil, err
		}
		views = append(views, ProductView{Product: product, Groups: groups})
	}
	return views, nil
}

// productGroups loads a product's modifier groups with their options.
func (s *menuService) productGroups(ctx context.Context, productID int64) ([]ModifierGroupView, error) {
	rows, err := s.repository.ListProductModifierGroups(ctx, productID)
	if err != nil {
		return nil, err
	}
	return modifierGroupsFromRows(rows), nil
}

// modifierGroupsFromRows folds the flat ListProductModifierGroups rows into
// groups with their options, preserving query order.
func modifierGroupsFromRows(rows []db.ListProductModifierGroupsRow) []ModifierGroupView {
	groups := make([]ModifierGroupView, 0)
	indices := make(map[int64]int)
	for _, row := range rows {
		index, exists := indices[row.GroupID]
		if !exists {
			index = len(groups)
			indices[row.GroupID] = index
			groups = append(groups, ModifierGroupView{
				ID: row.GroupID, Name: row.GroupName, MinSelections: row.MinSelections,
				MaxSelections: row.MaxSelections, IsRequired: row.IsRequired,
				SortOrder: row.ProductSortOrder, Options: make([]db.Modifier, 0),
			})
		}
		if row.ModifierID.Valid {
			groups[index].Options = append(groups[index].Options, db.Modifier{
				ID: row.ModifierID.Int64, GroupID: row.GroupID, Name: row.ModifierName.String,
				PriceDelta: row.PriceDelta.String, IsAvailable: row.IsAvailable.Bool,
				SortOrder: row.SortOrder.Int32,
			})
		}
	}
	return groups
}

// CreateCategory adds a category. Duplicate names are rejected with
// ErrConflict.
func (s *menuService) CreateCategory(ctx context.Context, name, description string, sortOrder int32) (db.Category, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Category{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.Category{}, fmt.Errorf("%w: category name is required", ErrInvalidInput)
	}
	if _, err := s.repository.GetCategoryByName(ctx, name); err == nil {
		return db.Category{}, ErrConflict
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.Category{}, fmt.Errorf("check category: %w", err)
	}
	category, err := s.repository.CreateCategory(ctx, db.CreateCategoryParams{
		Name: name, Description: description, SortOrder: sortOrder,
	})
	if err != nil {
		return db.Category{}, fmt.Errorf("create category: %w", err)
	}
	return category, nil
}

// CategoryByName returns a category by its unique name.
func (s *menuService) CategoryByName(ctx context.Context, name string) (db.Category, error) {
	category, err := s.repository.GetCategoryByName(ctx, name)
	return category, serviceRepositoryError(err)
}

// CreateProduct adds a product. Duplicate SKUs are rejected with ErrConflict.
func (s *menuService) CreateProduct(ctx context.Context, input CreateProductInput) (db.Product, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Product{}, err
	}
	name := strings.TrimSpace(input.Name)
	sku := strings.TrimSpace(input.SKU)
	if name == "" || sku == "" {
		return db.Product{}, fmt.Errorf("%w: product name and SKU are required", ErrInvalidInput)
	}
	price, err := utils.ParseMoney(input.Price)
	if err != nil {
		return db.Product{}, fmt.Errorf("%w: invalid product price", ErrInvalidInput)
	}
	if price < 0 {
		return db.Product{}, fmt.Errorf("%w: product price must be non-negative", ErrInvalidInput)
	}
	if _, err := s.repository.GetProductBySku(ctx, sku); err == nil {
		return db.Product{}, ErrConflict
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.Product{}, fmt.Errorf("check product: %w", err)
	}
	params := db.CreateProductParams{
		CategoryID: nullInt64(input.CategoryID), Name: name, Description: input.Description,
		Price: input.Price, Sku: nullString(&sku), IsAvailable: input.IsAvailable,
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Product{}, err
	}
	product, err := s.repository.CreateProductWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "product",
		AfterSummary: fmt.Sprintf("name=%s price=%s sku=%s available=%v", params.Name, params.Price, sku, params.IsAvailable),
	})
	if err != nil {
		return db.Product{}, fmt.Errorf("create product: %w", err)
	}
	return product, nil
}

// ProductBySku returns a product by its unique SKU.
func (s *menuService) ProductBySku(ctx context.Context, sku string) (db.Product, error) {
	product, err := s.repository.GetProductBySku(ctx, sku)
	return product, serviceRepositoryError(err)
}

// CreateModifierGroup adds a modifier group, validating its selection bounds.
func (s *menuService) CreateModifierGroup(ctx context.Context, name string, minSelections, maxSelections int32, required bool) (db.ModifierGroup, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.ModifierGroup{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.ModifierGroup{}, fmt.Errorf("%w: modifier group name is required", ErrInvalidInput)
	}
	if minSelections < 0 || maxSelections < minSelections || (required && minSelections < 1) {
		return db.ModifierGroup{}, fmt.Errorf("%w: invalid modifier group bounds", ErrInvalidInput)
	}
	if _, err := s.repository.GetModifierGroupByName(ctx, name); err == nil {
		return db.ModifierGroup{}, ErrConflict
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.ModifierGroup{}, fmt.Errorf("check modifier group: %w", err)
	}
	group, err := s.repository.CreateModifierGroup(ctx, db.CreateModifierGroupParams{
		Name: name, MinSelections: minSelections, MaxSelections: maxSelections, IsRequired: required,
	})
	if err != nil {
		return db.ModifierGroup{}, fmt.Errorf("create modifier group: %w", err)
	}
	return group, nil
}

// ModifierGroupByName returns a modifier group by its unique name.
func (s *menuService) ModifierGroupByName(ctx context.Context, name string) (db.ModifierGroup, error) {
	group, err := s.repository.GetModifierGroupByName(ctx, name)
	return group, serviceRepositoryError(err)
}

// AddModifier adds an option to a modifier group.
func (s *menuService) AddModifier(ctx context.Context, groupID int64, name, priceDelta string, sortOrder int32) (db.Modifier, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Modifier{}, err
	}
	name = strings.TrimSpace(name)
	if groupID < 1 || name == "" {
		return db.Modifier{}, fmt.Errorf("%w: modifier group and name are required", ErrInvalidInput)
	}
	parsed, err := utils.ParseMoney(priceDelta)
	if err != nil {
		return db.Modifier{}, fmt.Errorf("%w: invalid price delta", ErrInvalidInput)
	}
	if parsed < 0 {
		return db.Modifier{}, fmt.Errorf("%w: price delta must be non-negative", ErrInvalidInput)
	}
	modifier, err := s.repository.CreateModifier(ctx, db.CreateModifierParams{
		GroupID: groupID, Name: name, PriceDelta: utils.FormatMoney(parsed), SortOrder: sortOrder,
	})
	if err != nil {
		return db.Modifier{}, fmt.Errorf("create modifier: %w", err)
	}
	return modifier, nil
}

// AttachModifierGroup links a modifier group to a product.
func (s *menuService) AttachModifierGroup(ctx context.Context, productID, groupID int64, sortOrder int32) error {
	if err := s.requireManage(ctx); err != nil {
		return err
	}
	if productID < 1 || groupID < 1 {
		return fmt.Errorf("%w: product and modifier group are required", ErrInvalidInput)
	}
	return s.repository.AttachModifierGroup(ctx, db.AttachModifierGroupParams{
		ProductID: productID, GroupID: groupID, SortOrder: sortOrder,
	})
}

// SetProductImage updates a product's public image path.
func (s *menuService) SetProductImage(ctx context.Context, productID int64, imageURL string) error {
	if err := s.requireManage(ctx); err != nil {
		return err
	}
	if productID < 1 || strings.TrimSpace(imageURL) == "" {
		return fmt.Errorf("%w: product and image URL are required", ErrInvalidInput)
	}
	product, err := s.repository.GetProductByID(ctx, productID)
	if err != nil {
		return fmt.Errorf("get product: %w", serviceRepositoryError(err))
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	// The image change and its audit entry are written atomically (BR-AUD-01).
	if err := s.repository.SetProductImageWithAudit(ctx, db.SetProductImageParams{ID: productID, ImageUrl: imageURL}, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update_image", Entity: "product",
		BeforeSummary: product.ImageUrl, AfterSummary: imageURL,
	}); err != nil {
		return fmt.Errorf("set product image: %w", serviceRepositoryError(err))
	}
	return nil
}

// UpdateCategory updates a category. Duplicate names (owned by another
// category) are rejected with ErrConflict.
func (s *menuService) UpdateCategory(ctx context.Context, id int64, name, description string, sortOrder int32, isActive bool) (db.Category, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Category{}, err
	}
	if id < 1 {
		return db.Category{}, fmt.Errorf("%w: category is required", ErrInvalidInput)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.Category{}, fmt.Errorf("%w: category name is required", ErrInvalidInput)
	}
	if existing, err := s.repository.GetCategoryByName(ctx, name); err == nil {
		if existing.ID != id {
			return db.Category{}, ErrConflict
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.Category{}, fmt.Errorf("check category: %w", err)
	}
	category, err := s.repository.UpdateCategory(ctx, db.UpdateCategoryParams{
		ID: id, Name: name, Description: description, SortOrder: sortOrder, IsActive: isActive,
	})
	if err != nil {
		return db.Category{}, fmt.Errorf("update category: %w", serviceRepositoryError(err))
	}
	return category, nil
}

// UpdateProduct updates a product. Duplicate SKUs (owned by another product)
// are rejected with ErrConflict. Price must be a non-negative decimal with at
// most two places (BR-CAT-01).
func (s *menuService) UpdateProduct(ctx context.Context, id int64, input UpdateProductInput) (db.Product, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Product{}, err
	}
	if id < 1 {
		return db.Product{}, fmt.Errorf("%w: product is required", ErrInvalidInput)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return db.Product{}, fmt.Errorf("%w: product name is required", ErrInvalidInput)
	}
	sku := strings.TrimSpace(input.SKU)
	if sku == "" {
		return db.Product{}, fmt.Errorf("%w: product SKU is required", ErrInvalidInput)
	}
	price, err := utils.ParseMoney(input.Price)
	if err != nil {
		return db.Product{}, fmt.Errorf("%w: invalid product price", ErrInvalidInput)
	}
	if price < 0 {
		return db.Product{}, fmt.Errorf("%w: product price must be non-negative", ErrInvalidInput)
	}
	if existing, err := s.repository.GetProductBySku(ctx, sku); err == nil {
		if existing.ID != id {
			return db.Product{}, ErrConflict
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.Product{}, fmt.Errorf("check product: %w", err)
	}
	before, err := s.repository.GetProductByID(ctx, id)
	if err != nil {
		return db.Product{}, fmt.Errorf("get product: %w", serviceRepositoryError(err))
	}
	params := db.UpdateProductParams{
		ID: id, CategoryID: nullInt64(input.CategoryID), Name: name, Description: input.Description,
		Price: input.Price, Sku: nullString(&sku), IsAvailable: input.IsAvailable,
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Product{}, err
	}
	product, err := s.repository.UpdateProductWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update", Entity: "product",
		BeforeSummary: productSummary(before),
		AfterSummary:  fmt.Sprintf("name=%s price=%s sku=%s available=%v", params.Name, params.Price, sku, params.IsAvailable),
	})
	if err != nil {
		return db.Product{}, fmt.Errorf("update product: %w", serviceRepositoryError(err))
	}
	return product, nil
}

// ArchiveProduct marks a product as archived. Archived products are not
// sellable and are hidden from the customer catalog (BR-CAT-02, BR-CAT-05).
func (s *menuService) ArchiveProduct(ctx context.Context, productID int64) (db.Product, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Product{}, err
	}
	if productID < 1 {
		return db.Product{}, fmt.Errorf("%w: product is required", ErrInvalidInput)
	}
	before, err := s.repository.GetProductByID(ctx, productID)
	if err != nil {
		return db.Product{}, fmt.Errorf("get product: %w", serviceRepositoryError(err))
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Product{}, err
	}
	if err := s.repository.ArchiveProductWithAudit(ctx, productID, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "archive", Entity: "product",
		BeforeSummary: productSummary(before), AfterSummary: "archived=true",
	}); err != nil {
		return db.Product{}, fmt.Errorf("archive product: %w", serviceRepositoryError(err))
	}
	product, err := s.repository.GetProductByID(ctx, productID)
	if err != nil {
		return db.Product{}, fmt.Errorf("get product: %w", serviceRepositoryError(err))
	}
	return product, nil
}

// RestoreProduct un-archives a previously archived product.
func (s *menuService) RestoreProduct(ctx context.Context, productID int64) (db.Product, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Product{}, err
	}
	if productID < 1 {
		return db.Product{}, fmt.Errorf("%w: product is required", ErrInvalidInput)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Product{}, err
	}
	if err := s.repository.RestoreProductWithAudit(ctx, productID, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "restore", Entity: "product",
		AfterSummary: "archived=false",
	}); err != nil {
		return db.Product{}, fmt.Errorf("restore product: %w", serviceRepositoryError(err))
	}
	product, err := s.repository.GetProductByID(ctx, productID)
	if err != nil {
		return db.Product{}, fmt.Errorf("get product: %w", serviceRepositoryError(err))
	}
	return product, nil
}

// UpdateModifierGroup updates a modifier group, validating its selection
// bounds (BR-CAT-05). Duplicate names (owned by another group) are rejected
// with ErrConflict.
func (s *menuService) UpdateModifierGroup(ctx context.Context, id int64, name string, minSelections, maxSelections int32, required, isActive bool) (db.ModifierGroup, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.ModifierGroup{}, err
	}
	if id < 1 {
		return db.ModifierGroup{}, fmt.Errorf("%w: modifier group is required", ErrInvalidInput)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.ModifierGroup{}, fmt.Errorf("%w: modifier group name is required", ErrInvalidInput)
	}
	if minSelections < 0 || maxSelections < minSelections || (required && minSelections < 1) {
		return db.ModifierGroup{}, fmt.Errorf("%w: invalid modifier group bounds", ErrInvalidInput)
	}
	if existing, err := s.repository.GetModifierGroupByName(ctx, name); err == nil {
		if existing.ID != id {
			return db.ModifierGroup{}, ErrConflict
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.ModifierGroup{}, fmt.Errorf("check modifier group: %w", err)
	}
	group, err := s.repository.UpdateModifierGroup(ctx, db.UpdateModifierGroupParams{
		ID: id, Name: name, MinSelections: minSelections, MaxSelections: maxSelections,
		IsRequired: required, IsActive: isActive,
	})
	if err != nil {
		return db.ModifierGroup{}, fmt.Errorf("update modifier group: %w", serviceRepositoryError(err))
	}
	return group, nil
}

// UpdateModifier updates a modifier. Its price delta must be a non-negative
// decimal with at most two places (BR-CAT-01). The change is audited
// (BR-AUD-01).
func (s *menuService) UpdateModifier(ctx context.Context, id int64, name, priceDelta string, sortOrder int32, isAvailable bool) (db.Modifier, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Modifier{}, err
	}
	if id < 1 {
		return db.Modifier{}, fmt.Errorf("%w: modifier is required", ErrInvalidInput)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return db.Modifier{}, fmt.Errorf("%w: modifier name is required", ErrInvalidInput)
	}
	parsed, err := utils.ParseMoney(priceDelta)
	if err != nil {
		return db.Modifier{}, fmt.Errorf("%w: invalid price delta", ErrInvalidInput)
	}
	if parsed < 0 {
		return db.Modifier{}, fmt.Errorf("%w: price delta must be non-negative", ErrInvalidInput)
	}
	before, err := s.repository.GetModifierByID(ctx, id)
	if err != nil {
		return db.Modifier{}, serviceRepositoryError(err)
	}
	params := db.UpdateModifierParams{
		ID: id, Name: name, PriceDelta: utils.FormatMoney(parsed), SortOrder: sortOrder, IsAvailable: isAvailable,
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Modifier{}, err
	}
	modifier, err := s.repository.UpdateModifierWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update", Entity: "modifier",
		BeforeSummary: fmt.Sprintf("name=%s price_delta=%s sort_order=%d is_available=%v", before.Name, before.PriceDelta, before.SortOrder, before.IsAvailable),
		AfterSummary:  fmt.Sprintf("name=%s price_delta=%s sort_order=%d is_available=%v", params.Name, params.PriceDelta, params.SortOrder, params.IsAvailable),
	})
	if err != nil {
		return db.Modifier{}, fmt.Errorf("update modifier: %w", serviceRepositoryError(err))
	}
	return modifier, nil
}

// DetachModifierGroup removes the link between a product and a modifier group.
func (s *menuService) DetachModifierGroup(ctx context.Context, productID, groupID int64) error {
	if err := s.requireManage(ctx); err != nil {
		return err
	}
	if productID < 1 || groupID < 1 {
		return fmt.Errorf("%w: product and modifier group are required", ErrInvalidInput)
	}
	if err := s.repository.DetachModifierGroup(ctx, db.DetachModifierGroupParams{
		ProductID: productID, GroupID: groupID,
	}); err != nil {
		return fmt.Errorf("detach modifier group: %w", err)
	}
	return nil
}

// ProductByID returns a product regardless of availability (staff view).
func (s *menuService) ProductByID(ctx context.Context, id int64) (db.Product, error) {
	if id < 1 {
		return db.Product{}, fmt.Errorf("%w: product is required", ErrInvalidInput)
	}
	product, err := s.repository.GetProductByID(ctx, id)
	return product, serviceRepositoryError(err)
}

// Product returns a product with its modifier groups (staff view).
func (s *menuService) Product(ctx context.Context, id int64) (ProductView, error) {
	product, err := s.ProductByID(ctx, id)
	if err != nil {
		return ProductView{}, err
	}
	groups, err := s.productGroups(ctx, id)
	if err != nil {
		return ProductView{}, err
	}
	return ProductView{Product: product, Groups: groups}, nil
}

// ArchiveCategory hides a category and its products from the catalog
// (BR-CAT-04).
func (s *menuService) ArchiveCategory(ctx context.Context, id int64) (db.Category, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Category{}, err
	}
	if id < 1 {
		return db.Category{}, fmt.Errorf("%w: category is required", ErrInvalidInput)
	}
	if err := s.repository.ArchiveCategory(ctx, id); err != nil {
		return db.Category{}, fmt.Errorf("archive category: %w", serviceRepositoryError(err))
	}
	categories, err := s.repository.ListAllCategories(ctx)
	if err != nil {
		return db.Category{}, err
	}
	for _, category := range categories {
		if category.ID == id {
			return category, nil
		}
	}
	return db.Category{}, ErrNotFound
}

// RestoreCategory makes an archived category visible again.
func (s *menuService) RestoreCategory(ctx context.Context, id int64) (db.Category, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.Category{}, err
	}
	if id < 1 {
		return db.Category{}, fmt.Errorf("%w: category is required", ErrInvalidInput)
	}
	if err := s.repository.RestoreCategory(ctx, id); err != nil {
		return db.Category{}, fmt.Errorf("restore category: %w", serviceRepositoryError(err))
	}
	categories, err := s.repository.ListAllCategories(ctx)
	if err != nil {
		return db.Category{}, err
	}
	for _, category := range categories {
		if category.ID == id {
			return category, nil
		}
	}
	return db.Category{}, ErrNotFound
}

func (s *menuService) requireManage(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	return requirePermission(principal, "product.manage")
}

// ProductView is a product row with its modifier groups assembled.
type ProductView struct {
	db.Product
	Groups []ModifierGroupView
}

// ModifierGroupView is a modifier group with its selectable options.
type ModifierGroupView struct {
	ID            int64
	Name          string
	MinSelections int32
	MaxSelections int32
	IsRequired    bool
	SortOrder     int32
	Options       []db.Modifier
}

// paginate applies the shared page bounds to an in-memory list.
func paginate[T any](rows []T, pageSize, pageOffset int32) []T {
	pageSize, pageOffset = clampPage(pageSize, pageOffset)
	start := int(pageOffset)
	if start >= len(rows) {
		return []T{}
	}
	end := start + int(pageSize)
	if end > len(rows) {
		end = len(rows)
	}
	return rows[start:end]
}
