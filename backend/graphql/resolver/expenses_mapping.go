package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

func graphExpense(expense db.Expense) *model.Expense {
	return &model.Expense{
		ID: graphID(expense.ID), Date: expense.Date.Format("2006-01-02"),
		Category: expense.Category, Amount: graphMoney(expense.Amount),
		Description: expense.Description, CreatedBy: nullableID(expense.CreatedBy),
		CreatedAt: expense.CreatedAt, UpdatedAt: expense.UpdatedAt,
	}
}
