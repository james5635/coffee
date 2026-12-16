package service

import (
	"context"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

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
