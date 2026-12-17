package resolver

import (
	"context"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"strings"
)

func graphPayment(payment db.Payment) *model.Payment {
	return &model.Payment{
		ID:                graphID(payment.ID),
		Kind:              model.PaymentKind(strings.ToUpper(payment.Kind)),
		Status:            model.PaymentStatus(strings.ToUpper(payment.Status)),
		Method:            model.PaymentMethod(strings.ToUpper(payment.Method)),
		Amount:            graphMoney(payment.Amount),
		ExternalReference: nullableString(payment.ExternalReference),
		CreatedAt:         payment.CreatedAt,
		SettledAt:         nullableTime(payment.SettledAt),
	}
}

// graphPaymentWith attaches the receipt fields (order number and cashier) to a
// payment record (FR-PAY-05).
func graphPaymentWith(payment db.Payment, orderNumber string, cashierName *string) *model.Payment {
	result := graphPayment(payment)
	result.OrderNumber = orderNumber
	result.CashierName = cashierName
	return result
}

// paymentWithReceipt decorates a payment mutation result with the order number
// and, for staff callers, the cashier name (FR-PAY-05).
func (r *Resolver) paymentWithReceipt(ctx context.Context, payment db.Payment) *model.Payment {
	orderNumber := ""
	if order, err := r.Ordering.GetOrder(ctx, payment.OrderID); err == nil {
		orderNumber = graphID(order.OrderNumber.Int64)
	}
	var cashier *string
	if viewer, err := r.Auth.Viewer(ctx); err == nil {
		for _, role := range viewer.Roles {
			if role == "admin" || role == "cashier" || role == "barista" {
				name := viewer.DisplayName
				cashier = &name
				break
			}
		}
	}
	return graphPaymentWith(payment, orderNumber, cashier)
}
