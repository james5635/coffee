package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakeEmployeeRepository satisfies the interface through embedding.
type fakeEmployeeRepository struct{ repository.EmployeeRepository }

type statusEmployeeRepository struct {
	repository.EmployeeRepository
	employee db.GetEmployeeByIDRow
	captured db.UpdateEmployeeProfileParams
	revoked  bool
}

func (f *statusEmployeeRepository) GetEmployeeByID(context.Context, int64) (db.GetEmployeeByIDRow, error) {
	return f.employee, nil
}

func (f *statusEmployeeRepository) CountActiveAdmins(context.Context) (int32, error) {
	return 2, nil
}

func (f *statusEmployeeRepository) RevokeAllRefreshTokensForUser(context.Context, int64) error {
	f.revoked = true
	return nil
}

func (f *statusEmployeeRepository) UpdateEmployeeProfile(_ context.Context, params db.UpdateEmployeeProfileParams) (db.UpdateEmployeeProfileRow, error) {
	f.captured = params
	f.revoked = !params.IsActive // repository revokes sessions in the same tx
	return db.UpdateEmployeeProfileRow{
		ID: params.ID, Email: f.employee.Email, DisplayName: params.DisplayName,
		Phone: params.Phone, Position: params.Position, HireDate: params.HireDate,
		IsActive: params.IsActive, CreatedAt: f.employee.CreatedAt,
	}, nil
}

// Covers the employee status update bug: deactivation/reactivation must be
// included in the persisted profile update.
func TestUpdateEmployeePersistsActiveStatus(t *testing.T) {
	repo := &statusEmployeeRepository{employee: db.GetEmployeeByIDRow{
		ID: 7, Email: "emp@example.com", DisplayName: "Emp", Position: "Cashier",
		IsActive: true, RoleName: "cashier",
	}}
	svc := &employeeService{repository: repo}

	inactive := false
	view, err := svc.UpdateEmployee(adminPrincipal(), 7, UpdateEmployeeInput{IsActive: &inactive})
	if err != nil {
		t.Fatalf("UpdateEmployee deactivate: %v", err)
	}
	if repo.captured.IsActive {
		t.Fatal("UpdateEmployeeProfile did not receive is_active=false")
	}
	if !repo.revoked {
		t.Fatal("deactivation did not revoke refresh tokens")
	}
	if view.IsActive {
		t.Fatal("returned view still active after deactivation")
	}

	repo.employee.IsActive = false
	active := true
	view, err = svc.UpdateEmployee(adminPrincipal(), 7, UpdateEmployeeInput{IsActive: &active})
	if err != nil {
		t.Fatalf("UpdateEmployee reactivate: %v", err)
	}
	if !repo.captured.IsActive {
		t.Fatal("UpdateEmployeeProfile did not receive is_active=true")
	}
	if !view.IsActive {
		t.Fatal("returned view still inactive after reactivation")
	}
}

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
