package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

func graphCustomer(customer db.Customer) *model.Customer {
	return &model.Customer{
		ID: graphID(customer.ID), DisplayName: customer.DisplayName,
		Email: nullableString(customer.Email), Phone: nullableString(customer.Phone),
		CreatedAt: customer.CreatedAt,
	}
}
