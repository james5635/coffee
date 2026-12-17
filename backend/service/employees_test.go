package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/james5635/coffee/backend/repository"
)

// fakeEmployeeRepository satisfies the interface through embedding.
type fakeEmployeeRepository struct{ repository.EmployeeRepository }

// Covers BR-EMP-01: employees are staff; customers are never employees.
func TestCustomersCannotBeEmployees(t *testing.T) {
	svc := &employeeService{repository: &fakeEmployeeRepository{}}
	if _, err := svc.CreateEmployee(adminPrincipal(), CreateEmployeeInput{
		Email: "c@example.com", Password: "password123", DisplayName: "C", Role: "customer",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("customer role: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-EMP-04: employees with history are deactivated, never deleted.
func TestEmployeesWithHistoryAreDeactivatedNotDeleted(t *testing.T) {
	schema := readSchemaFiles(t)
	for _, forbidden := range []string{"deleteEmployee(", "deleteUser("} {
		if strings.Contains(schema, forbidden) {
			t.Errorf("schema exposes %q; employees with history are deactivated", forbidden)
		}
	}
	if !strings.Contains(schema, "deactivateEmployee(") {
		t.Errorf("schema does not expose deactivateEmployee")
	}
}
