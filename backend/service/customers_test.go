package service

import (
	"errors"
	"testing"

	"github.com/james5635/coffee/backend/repository"
)

// fakeCustomerRepository satisfies the interface through embedding.
type fakeCustomerRepository struct{ repository.CustomerRepository }

// Covers BR-CUST-02: a customer reads and updates only their own profile and
// orders; customer administration is staff-only.
func TestCustomersSeeOnlyTheirOwnData(t *testing.T) {
	auth := newAuthService(t, newFakeAuthRepository())
	customer := ctxWithPrincipal(principal(1, []string{"customer"}, nil))
	name := "Alice"
	if _, err := auth.UpdateProfile(customer, UpdateProfileInput{DisplayName: &name}); err != nil {
		t.Errorf("own profile: %v", err)
	}
	customers := NewCustomerService(&fakeCustomerRepository{})
	if _, err := customers.ListCustomers(customer, "", 0, 0); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer listing: expected ErrForbidden, got %v", err)
	}
}
