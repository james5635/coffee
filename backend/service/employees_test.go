package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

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

// fakeEmployeeTx records the writes CreateEmployee makes inside its transaction.
type fakeEmployeeTx struct {
	existing     *db.User
	profileErr   error
	created      bool
	roleReplaced bool
	profile      db.UpdateEmployeeProfileParams
}

func (f *fakeEmployeeTx) GetUserByEmail(_ context.Context, _ string) (db.User, error) {
	if f.existing != nil {
		return *f.existing, nil
	}
	return db.User{}, repository.ErrNotFound
}

func (f *fakeEmployeeTx) GetRoleByName(_ context.Context, name string) (db.GetRoleByNameRow, error) {
	return db.GetRoleByNameRow{ID: 2, Name: name}, nil
}

func (f *fakeEmployeeTx) CreateUserWithRoleAndAudit(_ context.Context, params db.CreateUserParams, _ int64, _ db.CreateAuditLogParams) (db.User, error) {
	f.created = true
	return db.User{ID: 42, Email: params.Email, DisplayName: params.DisplayName}, nil
}

func (f *fakeEmployeeTx) ReplaceUserRoleWithAudit(_ context.Context, _ int64, _ int64, _ db.CreateAuditLogParams) error {
	f.roleReplaced = true
	return nil
}

func (f *fakeEmployeeTx) ListUserRoles(_ context.Context, _ int64) ([]db.Role, error) {
	return []db.Role{{ID: 1, Name: "customer"}}, nil
}

func (f *fakeEmployeeTx) UpdateEmployeeProfileWithAudit(_ context.Context, params db.UpdateEmployeeProfileParams, _ db.CreateAuditLogParams) (db.UpdateEmployeeProfileRow, error) {
	if f.profileErr != nil {
		return db.UpdateEmployeeProfileRow{}, f.profileErr
	}
	f.profile = params
	return db.UpdateEmployeeProfileRow{
		ID: params.ID, Email: params.DisplayName, DisplayName: params.DisplayName,
		Phone: params.Phone, Position: params.Position, HireDate: params.HireDate,
		IsActive: params.IsActive, CreatedAt: time.Now(),
	}, nil
}

func (f *fakeEmployeeTx) GetEmployeeByID(_ context.Context, id int64) (db.GetEmployeeByIDRow, error) {
	return db.GetEmployeeByIDRow{
		ID: id, Email: "emp@example.com", DisplayName: f.profile.DisplayName,
		Position: f.profile.Position, HireDate: f.profile.HireDate,
		IsActive: f.profile.IsActive, RoleName: "cashier", CreatedAt: time.Now(),
	}, nil
}

type txEmployeeRepository struct {
	repository.EmployeeRepository
	tx      *fakeEmployeeTx
	invoked bool
}

func (r *txEmployeeRepository) WithinEmployeeTx(_ context.Context, fn func(repository.EmployeeTx) error) error {
	r.invoked = true
	return fn(r.tx)
}

// Covers the employee creation bug: an invalid hire date must be rejected
// before any account or role write happens.
func TestCreateEmployeeValidatesHireDateBeforeAnyWrite(t *testing.T) {
	repo := &txEmployeeRepository{tx: &fakeEmployeeTx{
		existing: &db.User{ID: 7, Email: "emp@example.com", DisplayName: "Existing"},
	}}
	svc := &employeeService{repository: repo}
	if _, err := svc.CreateEmployee(adminPrincipal(), CreateEmployeeInput{
		Email: "emp@example.com", Password: "password123", DisplayName: "Emp",
		Role: "cashier", HireDate: "2026-13-40",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid hire date: expected ErrInvalidInput, got %v", err)
	}
	if repo.invoked {
		t.Fatal("transaction started before hire date validation")
	}
	if repo.tx.roleReplaced || repo.tx.created {
		t.Fatal("account or role write happened before hire date validation")
	}
}

// Covers FR-EMP-02: linking an existing account replaces its role and
// persists the employment profile in the same operation.
func TestCreateEmployeeLinksExistingAccount(t *testing.T) {
	repo := &txEmployeeRepository{tx: &fakeEmployeeTx{
		existing: &db.User{ID: 7, Email: "emp@example.com", DisplayName: "Existing Name"},
	}}
	svc := &employeeService{repository: repo}
	view, err := svc.CreateEmployee(adminPrincipal(), CreateEmployeeInput{
		Email: "EMP@example.com", Password: "password123", DisplayName: "Ignored",
		Role: "cashier", Position: "Cashier", HireDate: "2026-01-15",
	})
	if err != nil {
		t.Fatalf("CreateEmployee: %v", err)
	}
	if !repo.tx.roleReplaced {
		t.Fatal("existing account role was not replaced")
	}
	if repo.tx.profile.ID != 7 || repo.tx.profile.DisplayName != "Existing Name" {
		t.Fatalf("profile write = %+v, want existing account 7 with its display name", repo.tx.profile)
	}
	if !repo.tx.profile.HireDate.Valid || repo.tx.profile.HireDate.Time.Format("2006-01-02") != "2026-01-15" {
		t.Fatalf("hire date not persisted: %+v", repo.tx.profile.HireDate)
	}
	if view.ID != 7 || view.Role != "cashier" || view.HireDate != "2026-01-15" {
		t.Fatalf("returned view = %+v", view)
	}
}

// A profile write failure must surface as an error; the rollback that keeps
// the account write from persisting is covered by the repository
// integration test.
func TestCreateEmployeeReturnsErrorWhenProfileWriteFails(t *testing.T) {
	repo := &txEmployeeRepository{tx: &fakeEmployeeTx{profileErr: errors.New("boom")}}
	svc := &employeeService{repository: repo}
	if _, err := svc.CreateEmployee(adminPrincipal(), CreateEmployeeInput{
		Email: "new@example.com", Password: "password123", DisplayName: "New", Role: "barista",
	}); err == nil {
		t.Fatal("expected profile write error, got nil")
	}
	if !repo.tx.created {
		t.Fatal("account creation was not attempted inside the transaction")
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
