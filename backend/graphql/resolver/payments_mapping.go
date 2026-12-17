package resolver

import (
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
