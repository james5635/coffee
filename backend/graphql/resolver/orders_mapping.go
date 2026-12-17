package resolver

import (
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func graphOrder(order service.OrderView) *model.Order {
	result := &model.Order{
		ID: graphID(order.ID), OrderNumber: orderNumber(order.OrderNumber.Int64),
		Status:       model.OrderStatus(strings.ToUpper(order.Status)),
		OrderType:    model.OrderType(strings.ToUpper(order.OrderType)),
		CustomerName: nullableString(order.CustomerName), CustomerEmail: nullableString(order.CustomerEmail),
		Notes:             order.Notes,
		Subtotal:          graphMoney(order.Subtotal),
		DiscountAmount:    graphMoney(order.DiscountAmount),
		PromotionCode:     nullableString(order.PromotionCode),
		PromotionDiscount: graphMoney(order.PromotionDiscount),
		TaxAmount:         graphMoney(order.TaxAmount),
		Total:             graphMoney(order.Total), Currency: order.Currency,
		CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt,
		CompletedAt:   nullableTime(order.CompletedAt),
		Items:         make([]*model.OrderItem, 0, len(order.Items)),
		Payments:      make([]*model.Payment, 0, len(order.Payments)),
		StatusHistory: make([]*model.OrderStatusEntry, 0, len(order.History)),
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
		result.Payments = append(result.Payments, graphPaymentWith(payment, orderNumber(order.OrderNumber.Int64), nil))
	}
	for _, entry := range order.History {
		result.StatusHistory = append(result.StatusHistory, graphStatusEntry(entry))
	}
	return result
}

func graphOrders(orders []service.OrderView) []*model.Order {
	result := make([]*model.Order, 0, len(orders))
	for _, order := range orders {
		result = append(result, graphOrder(order))
	}
	return result
}

func graphStatusEntry(entry db.OrderStatusHistory) *model.OrderStatusEntry {
	var from *model.OrderStatus
	if entry.FromStatus.Valid {
		status := model.OrderStatus(strings.ToUpper(entry.FromStatus.String))
		from = &status
	}
	return &model.OrderStatusEntry{
		ID: graphID(entry.ID), FromStatus: from,
		ToStatus: model.OrderStatus(strings.ToUpper(entry.ToStatus)),
		Reason:   entry.Reason, CreatedAt: entry.CreatedAt,
	}
}

func graphReceipt(receipt service.Receipt) *model.Receipt {
	order := graphOrder(receipt.Order)
	result := &model.Receipt{
		OrderNumber:   order.OrderNumber,
		ShopName:      receipt.Shop.Name,
		Currency:      order.Currency,
		CreatedAt:     order.CreatedAt,
		Items:         order.Items,
		Subtotal:      order.Subtotal,
		Discount:      order.DiscountAmount,
		PromotionCode: order.PromotionCode,
		Tax:           order.TaxAmount,
		Total:         order.Total,
		Payments:      make([]*model.ReceiptPayment, 0, len(receipt.Order.Payments)),
		Footer:        receipt.Shop.ReceiptFooter,
	}
	for _, payment := range receipt.Order.Payments {
		var cashier *string
		if payment.RecordedBy.Valid {
			if name, ok := receipt.Cashiers[payment.RecordedBy.Int64]; ok && name != "" {
				cashier = &name
			}
		}
		result.Payments = append(result.Payments, &model.ReceiptPayment{
			ID: graphID(payment.ID), Kind: model.PaymentKind(strings.ToUpper(payment.Kind)),
			Method: model.PaymentMethod(strings.ToUpper(payment.Method)),
			Amount: graphMoney(payment.Amount), ExternalReference: nullableString(payment.ExternalReference),
			CashierName: cashier, CreatedAt: payment.CreatedAt,
		})
	}
	return result
}

func derefInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
