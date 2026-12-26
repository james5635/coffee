package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

type employeeService struct {
	repository repository.EmployeeRepository
}

func NewEmployeeService(repository repository.EmployeeRepository) EmployeeService {
	return &employeeService{repository: repository}
}

// CreateEmployee creates the staff account (admin/cashier/barista) and its
// employment record in one operation (FR-EMP-01/02). All inputs are
// validated before any write, and the account, role and profile are written
// in a single transaction, so a failure leaves no partial state behind.
func (s *employeeService) CreateEmployee(ctx context.Context, input CreateEmployeeInput) (EmployeeView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return EmployeeView{}, err
	}
	if err := requireAdmin(ctx); err != nil {
		return EmployeeView{}, err
	}
	role := strings.TrimSpace(input.Role)
	if role == "" || role == "customer" {
		return EmployeeView{}, fmt.Errorf("%w: staff role is required", ErrInvalidInput)
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !strings.Contains(email, "@") {
		return EmployeeView{}, fmt.Errorf("%w: a valid email is required", ErrInvalidInput)
	}
	if len(input.Password) < 8 {
		return EmployeeView{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = email
	}
	var hireDate sql.NullTime
	if strings.TrimSpace(input.HireDate) != "" {
		parsed, err := time.Parse("2006-01-02", input.HireDate)
		if err != nil {
			return EmployeeView{}, fmt.Errorf("%w: invalid hire date (use YYYY-MM-DD)", ErrInvalidInput)
		}
		hireDate = sql.NullTime{Time: parsed, Valid: true}
	}
	// Hashing is pure, so it can safely happen before the transaction.
	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		return EmployeeView{}, fmt.Errorf("hash password: %w", err)
	}

	var created db.GetEmployeeByIDRow
	err = s.repository.WithinEmployeeTx(ctx, func(tx repository.EmployeeTx) error {
		newRole, err := tx.GetRoleByName(ctx, role)
		if err != nil {
			return fmt.Errorf("resolve role %q: %w", role, serviceRepositoryError(err))
		}
		existing, err := tx.GetUserByEmail(ctx, email)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("check user: %w", err)
		}
		var user db.User
		if err != nil {
			// New account: create it with its role and audit entry.
			user, err = tx.CreateUserWithRoleAndAudit(ctx, db.CreateUserParams{
				Email: email, PasswordHash: hash, DisplayName: displayName,
			}, newRole.ID, db.CreateAuditLogParams{
				ActorID: auditActorID(principal.UserID), Action: "create", Entity: "user",
				AfterSummary: fmt.Sprintf("role=%s", role),
			})
			if err != nil {
				return fmt.Errorf("create user with role %q: %w", role, err)
			}
		} else {
			// FR-EMP-02: an existing account is linked instead of duplicated.
			currentRoles, err := tx.ListUserRoles(ctx, existing.ID)
			if err != nil {
				return fmt.Errorf("list user roles: %w", err)
			}
			if err := tx.ReplaceUserRoleWithAudit(ctx, existing.ID, newRole.ID, db.CreateAuditLogParams{
				ActorID: auditActorID(principal.UserID), Action: "update_role", Entity: "user",
				BeforeSummary: roleNames(currentRoles), AfterSummary: role,
			}); err != nil {
				return fmt.Errorf("replace role: %w", serviceRepositoryError(err))
			}
			user = existing
		}
		if _, err := tx.UpdateEmployeeProfileWithAudit(ctx, db.UpdateEmployeeProfileParams{
			ID: user.ID, DisplayName: user.DisplayName,
			Phone:    nullStringFromPtr(strings.TrimSpace(input.Phone)),
			Position: strings.TrimSpace(input.Position), HireDate: hireDate,
			IsActive: true,
		}, db.CreateAuditLogParams{
			ActorID: auditActorID(principal.UserID), Action: "create", Entity: "employee",
			AfterSummary: fmt.Sprintf("email=%s role=%s", user.Email, role),
		}); err != nil {
			return fmt.Errorf("update employee profile: %w", err)
		}
		created, err = tx.GetEmployeeByID(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("get employee: %w", serviceRepositoryError(err))
		}
		return nil
	})
	if err != nil {
		return EmployeeView{}, err
	}
	return employeeView(created.ID, created.Email, created.DisplayName, created.Phone, created.Position, created.HireDate, created.IsActive, created.RoleName, created.CreatedAt), nil
}

// UpdateEmployeeRole replaces the employee's role while protecting the last
// active admin (BR-ACC-09, BR-EMP-05).
func (s *employeeService) UpdateEmployeeRole(ctx context.Context, id int64, role string) (EmployeeView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return EmployeeView{}, err
	}
	if err := requireAdmin(ctx); err != nil {
		return EmployeeView{}, err
	}
	if id < 1 {
		return EmployeeView{}, fmt.Errorf("%w: employee is required", ErrInvalidInput)
	}
	role = strings.TrimSpace(role)
	if role != "admin" && role != "cashier" && role != "barista" {
		return EmployeeView{}, fmt.Errorf("%w: staff role is required", ErrInvalidInput)
	}
	current, err := s.repository.GetEmployeeByID(ctx, id)
	if err != nil {
		return EmployeeView{}, serviceRepositoryError(err)
	}
	newRole, err := s.repository.GetRoleByName(ctx, role)
	if err != nil {
		return EmployeeView{}, fmt.Errorf("resolve role %q: %w", role, err)
	}
	// The repository enforces the last-active-admin guard atomically with the
	// role replacement (BR-ACC-09, BR-EMP-05).
	if err := s.repository.ReplaceUserRoleWithAudit(ctx, id, newRole.ID, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update_role", Entity: "employee",
		BeforeSummary: current.RoleName, AfterSummary: role,
	}); err != nil {
		return EmployeeView{}, fmt.Errorf("replace role: %w", serviceRepositoryError(err))
	}
	return employeeView(current.ID, current.Email, current.DisplayName, current.Phone, current.Position, current.HireDate, current.IsActive, role, current.CreatedAt), nil
}

func (s *employeeService) ListEmployees(ctx context.Context) ([]EmployeeView, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	rows, err := s.repository.ListEmployees(ctx)
	if err != nil {
		return nil, err
	}
	employees := make([]EmployeeView, 0, len(rows))
	for _, row := range rows {
		employees = append(employees, employeeView(row.ID, row.Email, row.DisplayName, row.Phone, row.Position, row.HireDate, row.IsActive, row.RoleName, row.CreatedAt))
	}
	return employees, nil
}

func (s *employeeService) GetEmployee(ctx context.Context, id int64) (EmployeeView, error) {
	if err := requireAdmin(ctx); err != nil {
		return EmployeeView{}, err
	}
	if id < 1 {
		return EmployeeView{}, fmt.Errorf("%w: employee is required", ErrInvalidInput)
	}
	row, err := s.repository.GetEmployeeByID(ctx, id)
	if err != nil {
		return EmployeeView{}, serviceRepositoryError(err)
	}
	return employeeView(row.ID, row.Email, row.DisplayName, row.Phone, row.Position, row.HireDate, row.IsActive, row.RoleName, row.CreatedAt), nil
}

func (s *employeeService) UpdateEmployee(ctx context.Context, id int64, input UpdateEmployeeInput) (EmployeeView, error) {
	if err := requireAdmin(ctx); err != nil {
		return EmployeeView{}, err
	}
	if id < 1 {
		return EmployeeView{}, fmt.Errorf("%w: employee is required", ErrInvalidInput)
	}
	current, err := s.repository.GetEmployeeByID(ctx, id)
	if err != nil {
		return EmployeeView{}, serviceRepositoryError(err)
	}
	displayName := current.DisplayName
	if input.DisplayName != nil && *input.DisplayName != "" {
		displayName = strings.TrimSpace(*input.DisplayName)
	}
	phone := current.Phone
	if input.Phone != nil {
		phone = nullStringFromPtr(*input.Phone)
	}
	position := current.Position
	if input.Position != nil && *input.Position != "" {
		position = strings.TrimSpace(*input.Position)
	}
	hireDate := current.HireDate
	if input.HireDate != nil && *input.HireDate != "" {
		parsed, err := time.Parse("2006-01-02", *input.HireDate)
		if err != nil {
			return EmployeeView{}, fmt.Errorf("%w: invalid hire date (use YYYY-MM-DD)", ErrInvalidInput)
		}
		hireDate = sql.NullTime{Time: parsed, Valid: true}
	}
	isActive := current.IsActive
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	// The repository locks active admins, enforces the last-admin guard and
	// persists is_active in one transaction (BR-EMP-03, BR-EMP-06, BR-ACC-09).
	row, err := s.repository.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID:          id,
		DisplayName: displayName,
		Phone:       phone,
		Position:    position,
		HireDate:    hireDate,
		IsActive:    isActive,
	})
	if err != nil {
		return EmployeeView{}, fmt.Errorf("update employee: %w", serviceRepositoryError(err))
	}
	return employeeView(row.ID, row.Email, row.DisplayName, row.Phone, row.Position, row.HireDate, row.IsActive, current.RoleName, row.CreatedAt), nil
}

func (s *employeeService) DeactivateEmployee(ctx context.Context, id int64, actorID int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if id < 1 {
		return fmt.Errorf("%w: employee is required", ErrInvalidInput)
	}
	current, err := s.repository.GetEmployeeByID(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	if !current.IsActive {
		return fmt.Errorf("%w: employee is already inactive", ErrInvalidInput)
	}
	if err := s.repository.SetEmployeeActive(ctx, id, false); err != nil {
		return fmt.Errorf("deactivate employee: %w", serviceRepositoryError(err))
	}
	return nil
}

func employeeView(id int64, email, displayName string, phone sql.NullString, position string, hireDate sql.NullTime, isActive bool, role string, createdAt time.Time) EmployeeView {
	return EmployeeView{
		ID:          id,
		Email:       email,
		DisplayName: displayName,
		Phone:       nullStringValue(phone),
		Position:    position,
		HireDate:    nullTimeValue(hireDate),
		IsActive:    isActive,
		Role:        role,
		CreatedAt:   createdAt,
	}
}

func nullStringFromPtr(v string) sql.NullString {
	if v == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: v, Valid: true}
}

func nullStringValue(ns sql.NullString) string {
	if !ns.Valid {
		return ""
	}
	return ns.String
}

func nullTimeValue(nt sql.NullTime) string {
	if !nt.Valid {
		return ""
	}
	return nt.Time.Format("2006-01-02")
}
