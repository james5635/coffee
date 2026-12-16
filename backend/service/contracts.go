package service

import (
	"context"

	"github.com/james5635/coffee/backend/db"
)

type MenuService interface {
	Categories(context.Context) ([]db.Category, error)
	Products(context.Context, *int64) ([]ProductView, error)
}

type OrderService interface {
	PlaceOrder(context.Context, PlaceOrderInput) (OrderView, error)
	GetOrder(context.Context, int64) (OrderView, error)
	PreparationQueue(context.Context) ([]OrderView, error)
	AdvanceStatus(context.Context, int64, string) (OrderView, error)
}

type PaymentService interface {
	RecordPayment(context.Context, RecordPaymentInput) (db.Payment, error)
	IssueRefund(context.Context, IssueRefundInput) (db.Payment, error)
}
