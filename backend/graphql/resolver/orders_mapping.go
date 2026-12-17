package resolver

import (
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
	"strings"
)

func graphOrder(order service.OrderView) *model.Order {
	result := &model.Order{
		ID: graphID(order.ID), OrderNumber: graphID(order.OrderNumber.Int64),
		Status:       model.OrderStatus(strings.ToUpper(order.Status)),
		OrderType:    model.OrderType(strings.ToUpper(order.OrderType)),
		CustomerName: nullableString(order.CustomerName), CustomerEmail: nullableString(order.CustomerEmail),
		Notes:          order.Notes,
		Subtotal:       graphMoney(order.Subtotal),
		DiscountAmount: graphMoney(order.DiscountAmount),
		TaxAmount:      graphMoney(order.TaxAmount),
		Total:          graphMoney(order.Total), Currency: order.Currency,
		CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt,
		CompletedAt: nullableTime(order.CompletedAt), Items: make([]*model.OrderItem, 0, len(order.Items)),
		Payments: make([]*model.Payment, 0, len(order.Payments)),
	}
	for _, item := range order.Items {
		mappedItem := &model.OrderItem{
			ID: graphID(item.ID), ProductID: nullableID(item.ProductID),
			ProductName: item.ProductName, Quantity: item.Quantity,
			UnitPrice: graphMoney(item.UnitPrice), LineTotal: graphMoney(item.LineTotal),
			SpecialInstructions: item.SpecialInstructions,
			Modifiers:           make([]*model.OrderItemModifier, 0, len(item.Modifiers)),
		}
		for _, modifier := range item.Modifiers {
			mappedItem.Modifiers = append(mappedItem.Modifiers, &model.OrderItemModifier{
				ID: graphID(modifier.ID), ModifierID: nullableID(modifier.ModifierID),
				ModifierName: modifier.ModifierName, PriceDelta: graphMoney(modifier.PriceDelta),
			})
		}
		result.Items = append(result.Items, mappedItem)
	}
	for _, payment := range order.Payments {
		result.Payments = append(result.Payments, graphPayment(payment))
	}
	return result
}
