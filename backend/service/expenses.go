package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

type expenseService struct {
	repository repository.ExpenseRepository
}

func NewExpenseService(repository repository.ExpenseRepository) ExpenseService {
	return &expenseService{repository: repository}
}

func (s *expenseService) CreateExpense(ctx context.Context, input CreateExpenseInput) (db.Expense, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Expense{}, err
	}
	expenseDate, category, amount, description, err := validateExpenseInput(input)
	if err != nil {
		return db.Expense{}, err
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Expense{}, err
	}
	params := db.CreateExpenseParams{
		Date:        expenseDate,
		Category:    category,
		Amount:      amount,
		Description: description,
		CreatedBy:   nullInt64(&principal.UserID),
	}
	expense, err := s.repository.CreateExpenseWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "expense",
		AfterSummary: fmt.Sprintf("date=%s category=%s amount=%s description=%s",
			params.Date.Format("2006-01-02"), params.Category, params.Amount, params.Description),
	})
	if err != nil {
		return db.Expense{}, fmt.Errorf("create expense: %w", err)
	}
	return expense, nil
}

func (s *expenseService) GetExpense(ctx context.Context, id int64) (db.Expense, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Expense{}, err
	}
	if id < 1 {
		return db.Expense{}, fmt.Errorf("%w: expense is required", ErrInvalidInput)
	}
	return s.repository.GetExpenseByID(ctx, id)
}

func (s *expenseService) ListExpenses(ctx context.Context, category string, startDate, endDate string, pageSize, pageOffset int32) ([]db.Expense, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListExpenses(ctx, category, startDate, endDate, pageSize, pageOffset)
}

func (s *expenseService) UpdateExpense(ctx context.Context, id int64, input UpdateExpenseInput) (db.Expense, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Expense{}, err
	}
	if id < 1 {
		return db.Expense{}, fmt.Errorf("%w: expense is required", ErrInvalidInput)
	}
	current, err := s.repository.GetExpenseByID(ctx, id)
	if err != nil {
		return db.Expense{}, serviceRepositoryError(err)
	}
	before := expenseSummary(current)
	date := current.Date.Format("2006-01-02")
	if input.Date != nil && *input.Date != "" {
		date = *input.Date
	}
	category := current.Category
	if input.Category != nil && *input.Category != "" {
		category = strings.TrimSpace(*input.Category)
	}
	amount := current.Amount
	if input.Amount != nil && *input.Amount != "" {
		amount = strings.TrimSpace(*input.Amount)
	}
	description := current.Description
	if input.Description != nil && *input.Description != "" {
		description = strings.TrimSpace(*input.Description)
	}
	_, _, parsedAmount, _, err := validateExpenseInput(CreateExpenseInput{
		Date:        date,
		Category:    category,
		Amount:      amount,
		Description: description,
	})
	if err != nil {
		return db.Expense{}, err
	}
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return db.Expense{}, fmt.Errorf("%w: invalid date (use YYYY-MM-DD)", ErrInvalidInput)
	}
	params := db.UpdateExpenseParams{
		ID:          id,
		Date:        parsedDate,
		Category:    category,
		Amount:      parsedAmount,
		Description: description,
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Expense{}, err
	}
	expense, err := s.repository.UpdateExpenseWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update", Entity: "expense",
		BeforeSummary: before,
		AfterSummary: fmt.Sprintf("date=%s category=%s amount=%s description=%s",
			params.Date.Format("2006-01-02"), params.Category, params.Amount, params.Description),
	})
	if err != nil {
		return db.Expense{}, fmt.Errorf("update expense: %w", err)
	}
	return expense, nil
}

func (s *expenseService) DeleteExpense(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if id < 1 {
		return fmt.Errorf("%w: expense is required", ErrInvalidInput)
	}
	current, err := s.repository.GetExpenseByID(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if err := s.repository.DeleteExpenseWithAudit(ctx, id, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "delete", Entity: "expense",
		BeforeSummary: expenseSummary(current),
	}); err != nil {
		return fmt.Errorf("delete expense: %w", err)
	}
	return nil
}

func validateExpenseInput(input CreateExpenseInput) (time.Time, string, string, string, error) {
	expenseDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return time.Time{}, "", "", "", fmt.Errorf("%w: invalid date (use YYYY-MM-DD)", ErrInvalidInput)
	}
	category := strings.TrimSpace(input.Category)
	if category == "" {
		return time.Time{}, "", "", "", fmt.Errorf("%w: expense category is required", ErrInvalidInput)
	}
	amount := strings.TrimSpace(input.Amount)
	if _, err := utils.ParseMoney(amount); err != nil {
		return time.Time{}, "", "", "", fmt.Errorf("%w: invalid expense amount", ErrInvalidInput)
	}
	money, err := utils.ParseMoney(amount)
	if err != nil {
		return time.Time{}, "", "", "", err
	}
	if money <= 0 {
		return time.Time{}, "", "", "", fmt.Errorf("%w: expense amount must be greater than zero", ErrInvalidInput)
	}
	description := strings.TrimSpace(input.Description)
	if description == "" {
		return time.Time{}, "", "", "", fmt.Errorf("%w: expense description is required", ErrInvalidInput)
	}
	return expenseDate, category, amount, description, nil
}

func expenseSummary(e db.Expense) string {
	return fmt.Sprintf("date=%s category=%s amount=%s description=%s",
		e.Date.Format("2006-01-02"), e.Category, e.Amount, e.Description)
}
