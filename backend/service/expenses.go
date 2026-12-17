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
	audit      repository.AuditRepository
}

func NewExpenseService(repository repository.ExpenseRepository, audit repository.AuditRepository) ExpenseService {
	return &expenseService{repository: repository, audit: audit}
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
	expense, err := s.repository.CreateExpense(ctx, db.CreateExpenseParams{
		Date:        expenseDate,
		Category:    category,
		Amount:      amount,
		Description: description,
		CreatedBy:   nullInt64(&principal.UserID),
	})
	if err != nil {
		return db.Expense{}, fmt.Errorf("create expense: %w", err)
	}
	if err := s.auditCreate(ctx, principal.UserID, "create", "expense", expense.ID, "", expenseSummary(expense)); err != nil {
		return db.Expense{}, err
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
	expense, err := s.repository.UpdateExpense(ctx, db.UpdateExpenseParams{
		ID:          id,
		Date:        parsedDate,
		Category:    category,
		Amount:      parsedAmount,
		Description: description,
	})
	if err != nil {
		return db.Expense{}, fmt.Errorf("update expense: %w", err)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Expense{}, err
	}
	if err := s.auditCreate(ctx, principal.UserID, "update", "expense", expense.ID, before, expenseSummary(expense)); err != nil {
		return db.Expense{}, err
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
	if err := s.repository.DeleteExpense(ctx, id); err != nil {
		return fmt.Errorf("delete expense: %w", err)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	return s.auditCreate(ctx, principal.UserID, "delete", "expense", id, expenseSummary(current), "")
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

func (s *expenseService) auditCreate(ctx context.Context, actorID int64, action, entity string, entityID int64, before, after string) error {
	_, err := s.audit.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:       auditActorID(actorID),
		Action:        action,
		Entity:        entity,
		EntityID:      nullInt64(&entityID),
		BeforeSummary: before,
		AfterSummary:  after,
	})
	return err
}

func expenseSummary(e db.Expense) string {
	return fmt.Sprintf("date=%s category=%s amount=%s description=%s",
		e.Date.Format("2006-01-02"), e.Category, e.Amount, e.Description)
}
