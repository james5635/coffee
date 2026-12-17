package resolver

import (
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

func graphPromotion(p db.Promotion) *model.Promotion {
	return &model.Promotion{
		ID: graphID(p.ID), Code: p.Code, Name: p.Name, Description: p.Description,
		Type: model.PromotionType(strings.ToUpper(p.Type)), Value: graphMoney(p.Value),
		MinSubtotal: graphMoney(p.MinSubtotal), MaxDiscount: nullableString(p.MaxDiscount),
		TotalUses: nullableInt32(p.TotalUses), UsesPerCustomer: nullableInt32(p.UsesPerCustomer),
		IsActive: p.IsActive, StartsAt: p.StartsAt, EndsAt: nullableTime(p.EndsAt),
		CreatedBy: nullableID(p.CreatedBy), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}
