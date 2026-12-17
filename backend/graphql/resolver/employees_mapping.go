package resolver

import (
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func graphEmployee(e service.EmployeeView) *model.Employee {
	return &model.Employee{
		ID: graphID(e.ID), Email: e.Email, DisplayName: e.DisplayName,
		Phone: optionalString(e.Phone), Position: optionalString(e.Position),
		HireDate: optionalString(e.HireDate), IsActive: e.IsActive,
		Role: e.Role, CreatedAt: e.CreatedAt,
	}
}
