package service

import (
	"context"
	"fmt"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

type paymentService struct{ repository repository.PaymentRepository }

func NewPaymentService(repo repository.PaymentRepository) PaymentService {
	return &paymentService{repository: repo}
}

func (s *paymentService) RecordPayment(ctx context.Context, input RecordPaymentInput) (db.Payment, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Payment{}, err
	}
	if err := requirePermission(principal, "payment.accept"); err != nil {
		return db.Payment{}, err
	}
	if input.OrderID < 1 || input.Amount <= 0 || !validPaymentMethod(input.Method) {
		return db.Payment{}, fmt.Errorf("%w: invalid payment details", ErrInvalidInput)
	}
	input.ExternalReference = cleanedString(input.ExternalReference)
	var recorded db.Payment
	err = s.repository.WithinPaymentTx(ctx, func(tx repository.PaymentTx) error {
		order, err := tx.GetOrderForUpdate(ctx, input.OrderID)
		if err != nil {
			return serviceRepositoryError(err)
		}
		if order.Status != OrderPending && order.Status != OrderAccepted {
			return ErrInvalidState
		}
		balance, err := paymentBalance(ctx, tx, input.OrderID)
		if err != nil {
			return err
		}
		total, err := ParseMoney(order.Total)
		if err != nil {
			return err
		}
		remaining := total - balance.Net()
		if remaining < 0 || input.Amount > remaining {
			return ErrInsufficient
		}
		recorded, err = tx.RecordSuccessfulPayment(ctx, db.RecordSuccessfulPaymentParams{
			OrderID: input.OrderID, RecordedBy: nullInt64(&principal.UserID),
			Method: input.Method, Amount: FormatMoney(input.Amount),
			ExternalReference: nullString(input.ExternalReference),
		})
		return err
	})
	return recorded, err
}

func (s *paymentService) IssueRefund(ctx context.Context, input IssueRefundInput) (db.Payment, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Payment{}, err
	}
	if err := requirePermission(principal, "payment.refund"); err != nil {
		return db.Payment{}, err
	}
	if input.OrderID < 1 || input.Amount <= 0 || !validPaymentMethod(input.Method) {
		return db.Payment{}, fmt.Errorf("%w: invalid refund details", ErrInvalidInput)
	}
	input.ExternalReference = cleanedString(input.ExternalReference)
	var refunded db.Payment
	err = s.repository.WithinPaymentTx(ctx, func(tx repository.PaymentTx) error {
		if _, err := tx.GetOrderForUpdate(ctx, input.OrderID); err != nil {
			return serviceRepositoryError(err)
		}
		balance, err := paymentBalance(ctx, tx, input.OrderID)
		if err != nil {
			return err
		}
		if input.Amount > balance.Net() {
			return ErrInsufficient
		}
		refunded, err = tx.CreateRefund(ctx, db.CreateRefundParams{
			OrderID: input.OrderID, RecordedBy: nullInt64(&principal.UserID),
			Method: input.Method, Amount: FormatMoney(input.Amount),
			ExternalReference: nullString(input.ExternalReference),
		})
		return err
	})
	return refunded, err
}

// paymentBalance reads the order's paid/refunded totals inside a transaction.
func paymentBalance(ctx context.Context, tx repository.PaymentTx, orderID int64) (PaymentBalance, error) {
	row, err := tx.GetPaymentBalanceForUpdate(ctx, orderID)
	if err != nil {
		return PaymentBalance{}, err
	}
	paid, err := ParseMoney(row.PaidTotal)
	if err != nil {
		return PaymentBalance{}, err
	}
	refunded, err := ParseMoney(row.RefundedTotal)
	if err != nil {
		return PaymentBalance{}, err
	}
	return PaymentBalance{Paid: paid, Refunded: refunded}, nil
}

func validPaymentMethod(method string) bool {
	switch method {
	case PaymentCash, PaymentCard, PaymentOnline, PaymentOther:
		return true
	default:
		return false
	}
}
