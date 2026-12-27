package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

type customerService struct {
	repository repository.CustomerRepository
}

func NewCustomerService(repository repository.CustomerRepository) CustomerService {
	return &customerService{repository: repository}
}

func (s *customerService) ListCustomers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.Customer, error) {
	if err := requirePermissionCustomer(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListCustomers(ctx, q, pageSize, pageOffset)
}

func (s *customerService) GetCustomer(ctx context.Context, id int64) (db.Customer, error) {
	if err := requirePermissionCustomer(ctx); err != nil {
		return db.Customer{}, err
	}
	if id < 1 {
		return db.Customer{}, fmt.Errorf("%w: customer is required", ErrInvalidInput)
	}
	return s.repository.GetCustomerByID(ctx, id)
}

func (s *customerService) UpdateCustomerProfile(ctx context.Context, id int64, input UpdateCustomerProfileInput) (db.Customer, error) {
	if err := requirePermissionCustomer(ctx); err != nil {
		return db.Customer{}, err
	}
	if id < 1 {
		return db.Customer{}, fmt.Errorf("%w: customer is required", ErrInvalidInput)
	}
	if input.DisplayName == nil && input.Phone == nil {
		return db.Customer{}, fmt.Errorf("%w: nothing to update", ErrInvalidInput)
	}
	displayName := ""
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
		if displayName == "" {
			return db.Customer{}, fmt.Errorf("%w: display name is required", ErrInvalidInput)
		}
	}
	phone := nullStringFromUpdatePtr(input.Phone)
	return s.repository.UpdateCustomerProfile(ctx, db.UpdateCustomerProfileParams{
		ID:          id,
		DisplayName: displayName,
		Phone:       phone,
	})
}

func (s *customerService) AnonymizeCustomer(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if id < 1 {
		return fmt.Errorf("%w: customer is required", ErrInvalidInput)
	}
	if err := s.repository.AnonymizeCustomer(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("anonymize customer: %w", err)
	}
	return nil
}

func (s *customerService) ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error) {
	if err := requirePermissionCustomer(ctx); err != nil {
		return nil, err
	}
	if customerID < 1 {
		return nil, fmt.Errorf("%w: customer is required", ErrInvalidInput)
	}
	return s.repository.ListCustomerOrders(ctx, customerID, pageSize, pageOffset)
}

func requirePermissionCustomer(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if !principal.HasRole("admin") && !principal.HasRole("cashier") {
		return fmt.Errorf("%w: admin or cashier role required", ErrForbidden)
	}
	return nil
}

func nullStringFromUpdatePtr(v *string) sql.NullString {
	if v == nil || *v == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}
