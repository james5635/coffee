package service

import (
	"context"
	"errors"
	"testing"

	"github.com/james5635/coffee/backend/repository"
)

// fakeCustomerRepository satisfies the interface through embedding.
type fakeCustomerRepository struct{ repository.CustomerRepository }

// fakeAnonymizeNotFoundRepository makes AnonymizeCustomer report that no
// customer exists.
type fakeAnonymizeNotFoundRepository struct{ repository.CustomerRepository }

func (f fakeAnonymizeNotFoundRepository) AnonymizeCustomer(ctx context.Context, id int64) error {
	return repository.ErrNotFound
}

// fakeAnonymizeOKRepository records that AnonymizeCustomer was called and
// reports success.
type fakeAnonymizeOKRepository struct {
	repository.CustomerRepository
	called bool
	id     int64
}

func (f *fakeAnonymizeOKRepository) AnonymizeCustomer(ctx context.Context, id int64) error {
	f.called = true
	f.id = id
	return nil
}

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

// Covers BR-CUST-03: anonymizing a nonexistent customer returns NOT_FOUND
// rather than reporting success.
func TestAnonymizeCustomerNotFound(t *testing.T) {
	admin := ctxWithPrincipal(principal(1, []string{"admin"}, nil))
	svc := NewCustomerService(&fakeAnonymizeNotFoundRepository{})
	if err := svc.AnonymizeCustomer(admin, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown customer: expected ErrNotFound, got %v", err)
	}
}

// Covers BR-CUST-03: anonymizing an existing customer delegates to the
// repository.
func TestAnonymizeCustomerDelegatesToRepository(t *testing.T) {
	admin := ctxWithPrincipal(principal(1, []string{"admin"}, nil))
	repo := &fakeAnonymizeOKRepository{}
	svc := NewCustomerService(repo)
	if err := svc.AnonymizeCustomer(admin, 42); err != nil {
		t.Fatalf("AnonymizeCustomer: %v", err)
	}
	if !repo.called || repo.id != 42 {
		t.Errorf("repository called = %v id = %d, want called=true id=42", repo.called, repo.id)
	}
}
