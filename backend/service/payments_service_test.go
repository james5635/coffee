package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// fakePaymentRepository is an in-memory test double for repository.PaymentRepository
// used by the payment service tests.
type fakePaymentRepository struct {
	mu        sync.Mutex
	orders    map[int64]db.Order
	customers map[int64]db.Customer // keyed by user ID
	balances  map[int64]db.GetOrderPaymentBalanceRow
	extRefs   map[string]db.Payment // keyed by external reference
	recorded  []db.Payment
}

func newFakePaymentRepository() *fakePaymentRepository {
	return &fakePaymentRepository{
		orders:    map[int64]db.Order{},
		customers: map[int64]db.Customer{},
		balances:  map[int64]db.GetOrderPaymentBalanceRow{},
		extRefs:   map[string]db.Payment{},
	}
}

func (f *fakePaymentRepository) WithinPaymentTx(ctx context.Context, fn func(repository.PaymentTx) error) error {
	return fn(&fakePaymentTx{repo: f})
}

type fakePaymentTx struct {
	repo *fakePaymentRepository
}

func (tx *fakePaymentTx) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	order, ok := tx.repo.orders[orderID]
	if !ok {
		return db.Order{}, repository.ErrNotFound
	}
	return order, nil
}

func (tx *fakePaymentTx) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	customer, ok := tx.repo.customers[userID]
	if !ok {
		return db.Customer{}, repository.ErrNotFound
	}
	return customer, nil
}

func (tx *fakePaymentTx) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	if row, ok := tx.repo.balances[orderID]; ok {
		return row, nil
	}
	return db.GetOrderPaymentBalanceRow{PaidTotal: "0.00", RefundedTotal: "0.00"}, nil
}

func (tx *fakePaymentTx) GetPaymentByExternalReference(ctx context.Context, ref sql.NullString) (db.Payment, error) {
	if !ref.Valid {
		return db.Payment{}, repository.ErrNotFound
	}
	payment, ok := tx.repo.extRefs[ref.String]
	if !ok {
		return db.Payment{}, repository.ErrNotFound
	}
	return payment, nil
}

func (tx *fakePaymentTx) RecordSuccessfulPayment(ctx context.Context, params db.RecordSuccessfulPaymentParams) (db.Payment, error) {
	payment := db.Payment{
		ID:                int64(len(tx.repo.recorded) + 1),
		OrderID:           params.OrderID,
		RecordedBy:        params.RecordedBy,
		Kind:              "payment",
		Status:            "succeeded",
		Method:            params.Method,
		Amount:            params.Amount,
		ExternalReference: params.ExternalReference,
		CreatedAt:         timeNow(),
		SettledAt:         sql.NullTime{Time: timeNow(), Valid: true},
	}
	tx.repo.recorded = append(tx.repo.recorded, payment)
	if params.ExternalReference.Valid {
		tx.repo.extRefs[params.ExternalReference.String] = payment
	}
	amount, err := utils.ParseMoney(params.Amount)
	if err == nil {
		tx.updatePaidBalance(params.OrderID, amount)
	}
	return payment, nil
}

func (tx *fakePaymentTx) CreateRefund(ctx context.Context, params db.CreateRefundParams) (db.Payment, error) {
	payment := db.Payment{
		ID:                int64(len(tx.repo.recorded) + 1),
		OrderID:           params.OrderID,
		RecordedBy:        params.RecordedBy,
		Kind:              "refund",
		Status:            "succeeded",
		Method:            params.Method,
		Amount:            params.Amount,
		ExternalReference: params.ExternalReference,
		CreatedAt:         timeNow(),
		SettledAt:         sql.NullTime{Time: timeNow(), Valid: true},
	}
	tx.repo.recorded = append(tx.repo.recorded, payment)
	amount, err := utils.ParseMoney(params.Amount)
	if err == nil {
		tx.updateRefundedBalance(params.OrderID, amount)
	}
	return payment, nil
}

func (tx *fakePaymentTx) updatePaidBalance(orderID int64, amount Money) {
	bal := tx.repo.balances[orderID]
	paid, err := utils.ParseMoney(bal.PaidTotal)
	if err != nil {
		return
	}
	paid, err = addMoney(paid, amount)
	if err != nil {
		return
	}
	bal.PaidTotal = utils.FormatMoney(paid)
	tx.repo.balances[orderID] = bal
}

func (tx *fakePaymentTx) updateRefundedBalance(orderID int64, amount Money) {
	bal := tx.repo.balances[orderID]
	refunded, err := utils.ParseMoney(bal.RefundedTotal)
	if err != nil {
		return
	}
	refunded, err = addMoney(refunded, amount)
	if err != nil {
		return
	}
	bal.RefundedTotal = utils.FormatMoney(refunded)
	tx.repo.balances[orderID] = bal
}

func timeNow() time.Time { return time.Now() }

func TestRecordPaymentRejectsInvalidInput(t *testing.T) {
	repo := newFakePaymentRepository()
	svc := NewPaymentService(repo)

	cashier := principal(1, []string{"cashier"}, []string{"payment.accept"})
	base := RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}

	// Unauthenticated callers fail closed.
	if _, err := svc.RecordPayment(context.Background(), base); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("error = %v, want %v", err, ErrUnauthenticated)
	}

	// Amount must be positive.
	input := base
	input.Amount = 0
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), input); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidInput)
	}
	input.Amount = -500
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), input); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidInput)
	}

	// Only CASH and QR are accepted (BR-PAY-01).
	input.Amount = 1000
	for _, method := range []string{"card", "online", "other"} {
		input.Method = method
		if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), input); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("method %q: error = %v, want %v", method, err, ErrInvalidInput)
		}
	}

	// QR requires an external reference (BR-PAY-04).
	input.Method = PaymentQR
	input.ExternalReference = nil
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), input); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidInput)
	}

	// Staff need the payment.accept permission.
	barista := principal(2, []string{"barista"}, []string{"order.update_status"})
	input.ExternalReference = strPtr("qr-1")
	if _, err := svc.RecordPayment(ctxWithPrincipal(barista), input); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
}

func TestRecordPaymentBalanceAndState(t *testing.T) {
	repo := newFakePaymentRepository()
	svc := NewPaymentService(repo)
	cashier := principal(1, []string{"cashier"}, []string{"payment.accept"})

	repo.orders[1] = db.Order{
		ID: 1, OrderNumber: sql.NullInt64{Int64: 1, Valid: true},
		Status: OrderCancelled, OrderType: "takeaway", Total: "10.00",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	// BR-PAY-09: no payment on a cancelled order.
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidState)
	}

	order := repo.orders[1]
	order.Status = OrderReady
	order.Total = "10.00"
	repo.orders[1] = order
	repo.balances[1] = balanceRow("0.00", "0.00")

	// Overpaying the outstanding balance is rejected (BR-PAY-02).
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1500)}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("error = %v, want %v", err, ErrInsufficient)
	}

	// Exact balance is accepted.
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Partial payment reduces the balance; a further payment may not exceed what remains.
	repo.balances[1] = balanceRow("3.00", "0.00") // 7.00 remains
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(700)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1)}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("error = %v, want %v", err, ErrInsufficient)
	}
}

func TestRecordPaymentRequiresUniqueQRReference(t *testing.T) {
	repo := newFakePaymentRepository()
	svc := NewPaymentService(repo)
	cashier := principal(1, []string{"cashier"}, []string{"payment.accept"})

	repo.orders[1] = db.Order{
		ID: 1, OrderNumber: sql.NullInt64{Int64: 1, Valid: true}, Status: OrderAccepted,
		OrderType: "takeaway", Total: "20.00", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.balances[1] = balanceRow("0.00", "0.00")

	first, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{
		OrderID: 1, Method: PaymentQR, Amount: Money(1000), ExternalReference: strPtr("qr-unique-1"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first.Method != PaymentQR || first.ExternalReference.String != "qr-unique-1" {
		t.Errorf("payment = %+v, want QR with reference qr-unique-1", first)
	}

	// Retrying with the same external reference is rejected (BR-PAY-04).
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{
		OrderID: 1, Method: PaymentQR, Amount: Money(1000), ExternalReference: strPtr("qr-unique-1"),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidInput)
	}

	// A different reference is accepted.
	if _, err := svc.RecordPayment(ctxWithPrincipal(cashier), RecordPaymentInput{
		OrderID: 1, Method: PaymentQR, Amount: Money(500), ExternalReference: strPtr("qr-unique-2"),
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordPaymentCustomerPaysOwnOnly(t *testing.T) {
	repo := newFakePaymentRepository()
	svc := NewPaymentService(repo)

	customerOwn := principal(9, []string{"customer"}, []string{"payment.accept"})
	customerOther := principal(10, []string{"customer"}, []string{"payment.accept"})

	repo.orders[1] = db.Order{
		ID: 1, OrderNumber: sql.NullInt64{Int64: 1, Valid: true}, CustomerID: sql.NullInt64{Int64: 5, Valid: true},
		Status: OrderAccepted, OrderType: "takeaway", Total: "10.00", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.customers[9] = db.Customer{
		ID:          5,
		UserID:      sql.NullInt64{Int64: 9, Valid: true},
		DisplayName: "Cara",
		Email:       sql.NullString{String: "cara@example.com", Valid: true},
	}
	repo.customers[10] = db.Customer{
		ID:          6,
		UserID:      sql.NullInt64{Int64: 10, Valid: true},
		DisplayName: "Pat",
		Email:       sql.NullString{String: "pat@example.com", Valid: true},
	}
	repo.balances[1] = balanceRow("0.00", "0.00")

	// BR-PAY-07: a customer can pay only for their own order.
	if _, err := svc.RecordPayment(ctxWithPrincipal(customerOwn), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}); err != nil {
		t.Fatalf("own order: unexpected error: %v", err)
	}
	if _, err := svc.RecordPayment(ctxWithPrincipal(customerOther), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}

	// Unknown customer is forbidden.
	repo.customers = map[int64]db.Customer{}
	if _, err := svc.RecordPayment(ctxWithPrincipal(customerOwn), RecordPaymentInput{OrderID: 1, Method: PaymentCash, Amount: Money(1000)}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
}

func TestIssueRefundRules(t *testing.T) {
	repo := newFakePaymentRepository()
	svc := NewPaymentService(repo)
	cashier := principal(1, []string{"cashier"}, []string{"payment.refund"})
	barista := principal(2, []string{"barista"}, []string{"order.update_status"})

	repo.orders[1] = db.Order{
		ID: 1, OrderNumber: sql.NullInt64{Int64: 1, Valid: true}, Status: OrderCancelled,
		OrderType: "takeaway", Total: "10.00", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	// BR-PAY-09: no refund on a cancelled order.
	if _, err := svc.IssueRefund(ctxWithPrincipal(cashier), IssueRefundInput{OrderID: 1, Method: PaymentCash, Amount: Money(500)}); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidState)
	}

	order := repo.orders[1]
	order.Status = OrderReady
	repo.orders[1] = order
	repo.balances[1] = balanceRow("0.00", "0.00")

	// BR-PAY-05: a refund may not exceed the net paid amount.
	if _, err := svc.IssueRefund(ctxWithPrincipal(cashier), IssueRefundInput{OrderID: 1, Method: PaymentCash, Amount: Money(500)}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("error = %v, want %v", err, ErrInsufficient)
	}

	// Refunds are cashier/admin only.
	if _, err := svc.IssueRefund(ctxWithPrincipal(barista), IssueRefundInput{OrderID: 1, Method: PaymentCash, Amount: Money(100)}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}

	repo.balances[1] = balanceRow("10.00", "2.00")
	if _, err := svc.IssueRefund(ctxWithPrincipal(cashier), IssueRefundInput{OrderID: 1, Method: PaymentCash, Amount: Money(800)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Refund above net paid after partial refunds.
	if _, err := svc.IssueRefund(ctxWithPrincipal(cashier), IssueRefundInput{OrderID: 1, Method: PaymentCash, Amount: Money(801)}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("error = %v, want %v", err, ErrInsufficient)
	}
}

func strPtr(s string) *string { return &s }

func (tx *fakePaymentTx) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return db.AuditLog{}, nil
}

func (tx *fakePaymentTx) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	return db.ShopSetting{PaymentMethods: "cash,qr"}, nil
}

func (f *fakePaymentRepository) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	return db.ShopSetting{PaymentMethods: "cash,qr"}, nil
}

// Covers BR-PAY-08: payments and refunds are immutable records.
func TestPaymentsAndRefundsAreImmutable(t *testing.T) {
	schema := readSchemaFiles(t)
	for _, forbidden := range []string{"updatePayment(", "deletePayment(", "updateRefund(", "deleteRefund("} {
		if strings.Contains(schema, forbidden) {
			t.Errorf("schema exposes %q; payments and refunds are immutable records", forbidden)
		}
	}
}

// Covers BR-GEN-09: financial records are never hard-deleted or rewritten.
func TestFinancialRecordsAreNotHardDeleted(t *testing.T) {
	schema := readSchemaFiles(t)
	for _, forbidden := range []string{
		"deleteOrder(", "deletePayment(", "deleteRefund(", "updatePayment(",
		"updateOrderPayment(", "deleteStockMovement(", "deleteAuditLog(",
	} {
		if strings.Contains(schema, forbidden) {
			t.Errorf("schema exposes %q; financial records must not be mutable/deletable", forbidden)
		}
	}
}
