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
}

type menuService struct {
	repository repository.MenuRepository
}

func NewMenuService(repo repository.MenuRepository) MenuService {
	return &menuService{repository: repo}
}

func (s *menuService) Categories(ctx context.Context) ([]db.Category, error) {
	return s.repository.ListCategories(ctx)
}

func (s *menuService) Products(ctx context.Context, categoryID *int64) ([]ProductView, error) {
	products, err := s.repository.ListProducts(ctx, categoryID)
	if err != nil {
		return nil, err
	}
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
func (s *menuService) CreateProduct(ctx context.Context, input CreateProductInput) (db.CreateProductRow, error) {
	if err := s.requireManage(ctx); err != nil {
		return db.CreateProductRow{}, err
	}
	name := strings.TrimSpace(input.Name)
	sku := strings.TrimSpace(input.SKU)
	if name == "" || sku == "" {
		return db.CreateProductRow{}, fmt.Errorf("%w: product name and SKU are required", ErrInvalidInput)
	}
	if _, err := utils.ParseMoney(input.Price); err != nil {
		return db.CreateProductRow{}, fmt.Errorf("%w: invalid product price", ErrInvalidInput)
	}
	if _, err := s.repository.GetProductBySku(ctx, sku); err == nil {
		return db.CreateProductRow{}, ErrConflict
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.CreateProductRow{}, fmt.Errorf("check product: %w", err)
	}
	product, err := s.repository.CreateProduct(ctx, db.CreateProductParams{
		CategoryID: nullInt64(input.CategoryID), Name: name, Description: input.Description,
		Price: input.Price, Sku: nullString(&sku),
	})
	if err != nil {
		return db.CreateProductRow{}, fmt.Errorf("create product: %w", err)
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
	if _, err := utils.ParseMoney(priceDelta); err != nil {
		return db.Modifier{}, fmt.Errorf("%w: invalid price delta", ErrInvalidInput)
	}
	modifier, err := s.repository.CreateModifier(ctx, db.CreateModifierParams{
		GroupID: groupID, Name: name, PriceDelta: priceDelta, SortOrder: sortOrder,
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
	return s.repository.SetProductImage(ctx, db.SetProductImageParams{ID: productID, ImageUrl: imageURL})
}

func (s *menuService) requireManage(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	return requirePermission(principal, "menu.manage")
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
