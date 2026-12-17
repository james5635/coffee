package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func graphCategory(category db.Category) *model.Category {
	return &model.Category{
		ID:          graphID(category.ID),
		Name:        category.Name,
		Description: category.Description,
		SortOrder:   category.SortOrder,
		IsActive:    category.IsActive,
		IsArchived:  category.IsArchived,
	}
}

func graphProduct(product service.ProductView) *model.Product {
	result := graphProductFromDB(db.Product{
		ID:          product.ID,
		CategoryID:  product.CategoryID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Sku:         product.Sku,
		IsAvailable: product.IsAvailable,
		ImageUrl:    product.ImageUrl,
		IsArchived:  product.IsArchived,
	})
	result.ModifierGroups = make([]*model.ModifierGroup, 0, len(product.Groups))
	for _, group := range product.Groups {
		result.ModifierGroups = append(result.ModifierGroups, graphModifierGroupFromView(group))
	}
	return result
}

// graphProductFromDB maps a persisted product row to the GraphQL model without
// its modifier groups (used by mutation responses).
func graphProductFromDB(product db.Product) *model.Product {
	return &model.Product{
		ID:             graphID(product.ID),
		CategoryID:     nullableID(product.CategoryID),
		Name:           product.Name,
		Description:    product.Description,
		Price:          graphMoney(product.Price),
		Sku:            nullableString(product.Sku),
		ImageURL:       product.ImageUrl,
		IsAvailable:    product.IsAvailable,
		IsArchived:     product.IsArchived,
		ModifierGroups: make([]*model.ModifierGroup, 0),
	}
}

func graphModifierGroup(group db.ModifierGroup) *model.ModifierGroup {
	return &model.ModifierGroup{
		ID:            graphID(group.ID),
		Name:          group.Name,
		MinSelections: group.MinSelections,
		MaxSelections: group.MaxSelections,
		IsRequired:    group.IsRequired,
		Modifiers:     make([]*model.Modifier, 0),
	}
}

func graphModifierGroupFromView(group service.ModifierGroupView) *model.ModifierGroup {
	mapped := graphModifierGroup(db.ModifierGroup{
		ID:            group.ID,
		Name:          group.Name,
		MinSelections: group.MinSelections,
		MaxSelections: group.MaxSelections,
		IsRequired:    group.IsRequired,
	})
	mapped.SortOrder = group.SortOrder
	mapped.Modifiers = make([]*model.Modifier, 0, len(group.Options))
	for _, modifier := range group.Options {
		mapped.Modifiers = append(mapped.Modifiers, graphModifier(modifier))
	}
	return mapped
}

func graphModifier(modifier db.Modifier) *model.Modifier {
	return &model.Modifier{
		ID:         graphID(modifier.ID),
		Name:       modifier.Name,
		PriceDelta: graphMoney(modifier.PriceDelta),
		SortOrder:  modifier.SortOrder,
	}
}
