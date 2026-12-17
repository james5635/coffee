package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakeExpenseRepository records the audits passed by the expense service.
type fakeExpenseRepository struct {
	repository.ExpenseRepository
	audits []db.CreateAuditLogParams
}

func (f *fakeExpenseRepository) CreateExpenseWithAudit(ctx context.Context, params db.CreateExpenseParams, audit db.CreateAuditLogParams) (db.Expense, error) {
	f.audits = append(f.audits, audit)
	return db.Expense{
		ID: 1, Date: params.Date, Category: params.Category, Amount: params.Amount,
		Description: params.Description, CreatedBy: params.CreatedBy,
	}, nil
}

// Covers BR-EXP-01: an expense has a date, category, positive amount and a
// description.
func TestExpenseFieldsAreValidated(t *testing.T) {
	svc := NewExpenseService(&fakeExpenseRepository{})
	ctx := adminPrincipal()
	cases := []CreateExpenseInput{
		{Date: "not-a-date", Category: "rent", Amount: "10.00", Description: "x"},
		{Date: "2026-12-17", Category: " ", Amount: "10.00", Description: "x"},
		{Date: "2026-12-17", Category: "rent", Amount: "0", Description: "x"},
		{Date: "2026-12-17", Category: "rent", Amount: "-1.00", Description: "x"},
		{Date: "2026-12-17", Category: "rent", Amount: "10.00", Description: " "},
	}
	for _, input := range cases {
		if _, err := svc.CreateExpense(ctx, input); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("input %+v: expected ErrInvalidInput, got %v", input, err)
		}
	}
}

// Covers BR-EXP-02: only an admin changes expenses and every change is audited.
func TestExpensesAreAdminOnlyAndAudited(t *testing.T) {
	repo := &fakeExpenseRepository{}
	svc := NewExpenseService(repo)
	cashier := ctxWithPrincipal(principal(1, []string{"cashier"}, nil))
	if _, err := svc.CreateExpense(cashier, CreateExpenseInput{Date: "2026-12-17", Category: "rent", Amount: "10.00", Description: "x"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.CreateExpense(adminPrincipal(), CreateExpenseInput{Date: "2026-12-17", Category: "rent", Amount: "10.00", Description: "x"}); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if len(repo.audits) != 1 || repo.audits[0].Entity != "expense" {
		t.Errorf("audits = %+v, want one expense entry", repo.audits)
	}
}

// Covers BR-EXP-03: expenses are reported by their date in the shop timezone.
func TestExpenseTotalsUseShopLocalDates(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "Asia/Phnom_Penh", TaxRate: "0.00000"}
	svc := NewReportService(repo, nil)
	start := time.Date(2026, 12, 17, 18, 0, 0, 0, time.UTC) // 18 Dec 01:00 local
	end := time.Date(2026, 12, 18, 18, 0, 0, 0, time.UTC)   // 19 Dec 01:00 local
	if _, err := svc.FinancialReport(adminPrincipal(), start, end); err != nil {
		t.Fatalf("FinancialReport: %v", err)
	}
	wantStart := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	if !repo.lastExpenseStart.Equal(wantStart) || !repo.lastExpenseEnd.Equal(wantEnd) {
		t.Errorf("expense bounds = %s..%s, want %s..%s", repo.lastExpenseStart, repo.lastExpenseEnd, wantStart, wantEnd)
	}
}
