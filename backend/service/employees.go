package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

type employeeService struct {
	repository repository.EmployeeRepository
	audit      repository.AuditRepository
	accounts   AuthService
}

func NewEmployeeService(repository repository.EmployeeRepository, audit repository.AuditRepository, accounts AuthService) EmployeeService {
	return &employeeService{repository: repository, audit: audit, accounts: accounts}
}

// CreateEmployee creates the staff account (admin/cashier/barista) and its
// employment record in one operation (FR-EMP-01/02).
func (s *employeeService) CreateEmployee(ctx context.Context, input CreateEmployeeInput) (EmployeeView, error) {
	if err := requireAdmin(ctx); err != nil {
		return EmployeeView{}, err
	}
	role := strings.TrimSpace(input.Role)
	if role == "" || role == "customer" {
		return EmployeeView{}, fmt.Errorf("%w: staff role is required", ErrInvalidInput)
	}
	user, err := s.accounts.CreateStaffUser(ctx, CreateStaffInput{
		RegisterInput: RegisterInput{
			Email: input.Email, Password: input.Password, DisplayName: input.DisplayName,
		},
		Role: role,
	})
	if err != nil {
		return EmployeeView{}, err
	}
	var hireDate sql.NullTime
	if strings.TrimSpace(input.HireDate) != "" {
		parsed, err := time.Parse("2006-01-02", input.HireDate)
		if err != nil {
			return EmployeeView{}, fmt.Errorf("%w: invalid hire date (use YYYY-MM-DD)", ErrInvalidInput)
		}
		hireDate = sql.NullTime{Time: parsed, Valid: true}
	}
	if _, err := s.repository.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID: user.ID, DisplayName: user.DisplayName,
		Phone:    nullStringFromPtr(strings.TrimSpace(input.Phone)),
		Position: strings.TrimSpace(input.Position), HireDate: hireDate,
	}); err != nil {
		return EmployeeView{}, fmt.Errorf("update employee profile: %w", err)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return EmployeeView{}, err
	}
	if _, err := s.audit.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "employee",
		EntityID:     nullInt64(&user.ID),
		AfterSummary: fmt.Sprintf("email=%s role=%s", user.Email, role),
	}); err != nil {
		return EmployeeView{}, fmt.Errorf("record audit log: %w", err)
	}
	row, err := s.repository.GetEmployeeByID(ctx, user.ID)
	if err != nil {
		return EmployeeView{}, serviceRepositoryError(err)
	}
	return employeeView(row.ID, row.Email, row.DisplayName, row.Phone, row.Position, row.HireDate, row.IsActive, row.RoleName, row.CreatedAt), nil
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
	if current.RoleName == "admin" && role != "admin" && current.IsActive {
		admins, err := s.repository.CountActiveAdmins(ctx)
		if err != nil {
			return EmployeeView{}, fmt.Errorf("count active admins: %w", err)
		}
		if admins <= 1 {
			return EmployeeView{}, fmt.Errorf("%w: cannot demote the last active admin", ErrForbidden)
		}
	}
	roles, err := s.repository.ListUserRoles(ctx, id)
	if err != nil {
		return EmployeeView{}, err
	}
	newRole, err := s.repository.GetRoleByName(ctx, role)
	if err != nil {
		return EmployeeView{}, fmt.Errorf("resolve role %q: %w", role, err)
	}
	for _, old := range roles {
		if err := s.repository.RemoveRoleFromUser(ctx, db.RemoveRoleFromUserParams{UserID: id, RoleID: old.ID}); err != nil {
			return EmployeeView{}, fmt.Errorf("remove role: %w", err)
		}
	}
	if err := s.repository.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: id, RoleID: newRole.ID}); err != nil {
		return EmployeeView{}, fmt.Errorf("assign role: %w", err)
	}
	if _, err := s.audit.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update_role", Entity: "employee",
		EntityID: nullInt64(&id), BeforeSummary: current.RoleName, AfterSummary: role,
	}); err != nil {
		return EmployeeView{}, fmt.Errorf("record audit log: %w", err)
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
	// Deactivating an employee revokes their sessions (BR-EMP-03); the last
	// active admin cannot be deactivated (BR-EMP-06 / BR-ACC-09).
	if !isActive && current.IsActive {
		if current.RoleName == "admin" {
			activeAdmins, err := s.repository.CountActiveAdmins(ctx)
			if err != nil {
				return EmployeeView{}, fmt.Errorf("count active admins: %w", err)
			}
			if activeAdmins <= 1 {
				return EmployeeView{}, fmt.Errorf("%w: cannot deactivate the last active admin", ErrForbidden)
			}
		}
		if err := s.repository.RevokeAllRefreshTokensForUser(ctx, current.ID); err != nil {
			return EmployeeView{}, fmt.Errorf("revoke employee sessions: %w", err)
		}
	}
	row, err := s.repository.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID:          id,
		DisplayName: displayName,
		Phone:       phone,
		Position:    position,
		HireDate:    hireDate,
	})
	if err != nil {
		return EmployeeView{}, fmt.Errorf("update employee: %w", err)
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
	if current.RoleName == "admin" {
		activeAdmins, err := s.repository.CountActiveAdmins(ctx)
		if err != nil {
			return fmt.Errorf("count active admins: %w", err)
		}
		if activeAdmins <= 1 {
			return fmt.Errorf("%w: cannot deactivate the last active admin", ErrForbidden)
		}
	}
	if err := s.repository.SetEmployeeActive(ctx, id, false); err != nil {
		return fmt.Errorf("deactivate employee: %w", err)
	}
	if err := s.repository.RevokeAllRefreshTokensForUser(ctx, current.ID); err != nil {
		return fmt.Errorf("revoke employee sessions: %w", err)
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
