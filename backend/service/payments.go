package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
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
	if input.Method == PaymentQR && input.ExternalReference == nil {
		return db.Payment{}, fmt.Errorf("%w: QR payments require an external reference", ErrInvalidInput)
	}
	var recorded db.Payment
	err = s.repository.WithinPaymentTx(ctx, func(tx repository.PaymentTx) error {
		order, err := tx.GetOrderForUpdate(ctx, input.OrderID)
		if err != nil {
			return serviceRepositoryError(err)
		}
		// BR-PAY-09: no payment on a cancelled order.
		if order.Status == OrderCancelled {
			return ErrInvalidState
		}
		// BR-PAY-01 / BR-SET-03: only methods enabled in settings are accepted.
		settings, err := tx.GetShopSettings(ctx)
		if err != nil {
			return fmt.Errorf("get shop settings: %w", err)
		}
		if !paymentMethodEnabled(settings.PaymentMethods, input.Method) {
			return fmt.Errorf("%w: payment method is disabled", ErrInvalidInput)
		}
		// BR-PAY-07: a customer can pay only for their own order.
		if principal.HasRole(OrderCustomer) && !isStaff(principal) {
			customer, err := tx.GetCustomerByUserID(ctx, principal.UserID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return ErrForbidden
				}
				return err
			}
			if !order.CustomerID.Valid || order.CustomerID.Int64 != customer.ID {
				return ErrForbidden
			}
		}
		balance, err := paymentBalance(ctx, tx, input.OrderID)
		if err != nil {
			return err
		}
		total, err := utils.ParseMoney(order.Total)
		if err != nil {
			return err
		}
		// BR-PAY-02: a payment may not exceed the outstanding balance.
		remaining := total - balance.Net()
		if remaining < 0 || input.Amount > remaining {
			return ErrInsufficient
		}
		// BR-PAY-04: a QR external reference must be unique per payment.
		if input.Method == PaymentQR && input.ExternalReference != nil {
			if _, err := tx.GetPaymentByExternalReference(ctx, sql.NullString{String: *input.ExternalReference, Valid: true}); err == nil {
				return fmt.Errorf("%w: external reference already in use", ErrInvalidInput)
			} else if !errors.Is(err, repository.ErrNotFound) {
				return err
			}
		}
		recorded, err = tx.RecordSuccessfulPayment(ctx, db.RecordSuccessfulPaymentParams{
			OrderID: input.OrderID, RecordedBy: nullInt64(&principal.UserID),
			Method: input.Method, Amount: utils.FormatMoney(input.Amount),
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
		order, err := tx.GetOrderForUpdate(ctx, input.OrderID)
		if err != nil {
			return serviceRepositoryError(err)
		}
		// BR-PAY-09: no refund on a cancelled order.
		if order.Status == OrderCancelled {
			return ErrInvalidState
		}
		balance, err := paymentBalance(ctx, tx, input.OrderID)
		if err != nil {
			return err
		}
		// BR-PAY-05: a refund may not exceed the net paid amount.
		if input.Amount > balance.Net() {
			return ErrInsufficient
		}
		refunded, err = tx.CreateRefund(ctx, db.CreateRefundParams{
			OrderID: input.OrderID, RecordedBy: nullInt64(&principal.UserID),
			Method: input.Method, Amount: utils.FormatMoney(input.Amount),
			ExternalReference: nullString(input.ExternalReference),
		})
		if err != nil {
			return err
		}
		// BR-AUD-01: refunds are audited in the same transaction.
		if _, err := tx.CreateAuditLog(ctx, db.CreateAuditLogParams{
			ActorID: auditActorID(principal.UserID), Action: "refund", Entity: "payment",
			EntityID:      nullInt64(&refunded.ID),
			BeforeSummary: fmt.Sprintf("net_paid=%s", utils.FormatMoney(balance.Net())),
			AfterSummary:  fmt.Sprintf("amount=%s method=%s", utils.FormatMoney(input.Amount), input.Method),
		}); err != nil {
			return fmt.Errorf("record audit log: %w", err)
		}
		return nil
	})
	return refunded, err
}

// paymentBalance reads the order's paid/refunded totals inside a transaction.
func paymentBalance(ctx context.Context, tx repository.PaymentTx, orderID int64) (PaymentBalance, error) {
	row, err := tx.GetPaymentBalanceForUpdate(ctx, orderID)
	if err != nil {
		return PaymentBalance{}, err
	}
	paid, err := utils.ParseMoney(row.PaidTotal)
	if err != nil {
		return PaymentBalance{}, err
	}
	refunded, err := utils.ParseMoney(row.RefundedTotal)
	if err != nil {
		return PaymentBalance{}, err
	}
	return PaymentBalance{Paid: paid, Refunded: refunded}, nil
}

// paymentMethodEnabled reports whether a method is enabled in shop settings.
func paymentMethodEnabled(setting, method string) bool {
	for _, enabled := range strings.Split(setting, ",") {
		if strings.TrimSpace(enabled) == method {
			return true
		}
	}
	return false
}

func validPaymentMethod(method string) bool {
	switch method {
	case PaymentCash, PaymentQR:
		return true
	default:
		return false
	}
}

// Payment kinds, statuses and methods stored as TEXT (see the CHECK
// constraints in the migrations).
const (
	PaymentKindPayment  = "payment"
	PaymentKindRefund   = "refund"
	PaymentStatusOK     = "succeeded"
	PaymentStatusFailed = "failed"

	PaymentCash = "cash"
	PaymentQR   = "qr"
)

type PaymentBalance struct {
	Paid     Money
	Refunded Money
}

func (b PaymentBalance) Net() Money { return b.Paid - b.Refunded }

type RecordPaymentInput struct {
	OrderID           int64
	Method            string
	Amount            Money
	ExternalReference *string
}

type IssueRefundInput struct {
	OrderID           int64
	Method            string
	Amount            Money
	ExternalReference *string
}
