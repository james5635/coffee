package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func graphCategory(category db.Category) *model.Category {
	return &model.Category{
		ID: graphID(category.ID), Name: category.Name,
		Description: category.Description, SortOrder: category.SortOrder,
	}
}

func graphProduct(product service.ProductView) *model.Product {
	result := &model.Product{
		ID: graphID(product.ID), CategoryID: nullableID(product.CategoryID),
		Name: product.Name, Description: product.Description,
		Price: graphMoney(product.Price), Sku: nullableString(product.Sku),
		ImageURL:       product.ImageUrl,
		ModifierGroups: make([]*model.ModifierGroup, 0, len(product.Groups)),
	}
	for _, group := range product.Groups {
		mappedGroup := &model.ModifierGroup{
			ID: graphID(group.ID), Name: group.Name, MinSelections: group.MinSelections,
			MaxSelections: group.MaxSelections, IsRequired: group.IsRequired,
			SortOrder: group.SortOrder, Modifiers: make([]*model.Modifier, 0, len(group.Options)),
		}
		for _, modifier := range group.Options {
			mappedGroup.Modifiers = append(mappedGroup.Modifiers, &model.Modifier{
				ID: graphID(modifier.ID), Name: modifier.Name,
				PriceDelta: graphMoney(modifier.PriceDelta), SortOrder: modifier.SortOrder,
			})
		}
		result.ModifierGroups = append(result.ModifierGroups, mappedGroup)
	}
	return result
}
