package resolver

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func TestValidateInputUsesGoTagStructTags(t *testing.T) {
	if _, ok := reflect.TypeOf(model.RegisterCustomerInput{}).FieldByName("Email"); !ok {
		t.Fatal("RegisterCustomerInput.Email missing")
	}
	field, _ := reflect.TypeOf(model.RegisterCustomerInput{}).FieldByName("Email")
	if field.Tag.Get("validate") != "required,email" {
		t.Fatalf("generated validate tag = %q, want required,email", field.Tag.Get("validate"))
	}

	valid := model.RegisterCustomerInput{Email: "alice@example.com", Password: "password123", DisplayName: "Alice"}
	if err := validateInput(valid); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
	for _, tc := range []struct {
		name  string
		input model.RegisterCustomerInput
		want  string
	}{
		{"missing email", model.RegisterCustomerInput{Password: "password123"}, "Email"},
		{"bad email", model.RegisterCustomerInput{Email: "not-an-email", Password: "password123"}, "Email"},
		{"short password", model.RegisterCustomerInput{Email: "alice@example.com", Password: "short"}, "Password"},
	} {
		err := validateInput(tc.input)
		if !errors.Is(err, service.ErrInvalidInput) {
			t.Fatalf("%s: expected ErrInvalidInput, got %v", tc.name, err)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q should mention %s", tc.name, err, tc.want)
		}
		code, _ := errorCodeAndMessage(err)
		if code != "BAD_USER_INPUT" {
			t.Errorf("%s: code = %q, want BAD_USER_INPUT", tc.name, code)
		}
	}
}

func TestValidateInputDivesIntoNestedInputs(t *testing.T) {
	validOrder := model.PlaceOrderInput{
		OrderType: model.OrderTypeTakeaway,
		Items:     []*model.PlaceOrderItemInput{{ProductID: graphID(1), Quantity: 2}},
	}
	if err := validateInput(validOrder); err != nil {
		t.Fatalf("valid order rejected: %v", err)
	}
	invalidOrder := model.PlaceOrderInput{
		OrderType: model.OrderTypeTakeaway,
		Items:     []*model.PlaceOrderItemInput{{ProductID: graphID(1), Quantity: 0}},
	}
	if err := validateInput(invalidOrder); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("zero item quantity: expected ErrInvalidInput, got %v", err)
	}
	emptyItems := model.PlaceOrderInput{OrderType: model.OrderTypeTakeaway}
	if err := validateInput(emptyItems); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("missing items: expected ErrInvalidInput, got %v", err)
	}

	messages := []*model.ChatMessageInput{{Role: "hacker", Parts: model.JSON{map[string]any{"type": "text", "text": "hi"}}}}
	if err := validateInput(messages); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("invalid message role: expected ErrInvalidInput, got %v", err)
	}
}

func TestResolversValidateBeforeCallingServices(t *testing.T) {
	// Nil service dependencies prove validation short-circuits before dispatch.
	r := &mutationResolver{&Resolver{}}
	if _, err := r.RegisterCustomer(adminGraphQLContext(), model.RegisterCustomerInput{
		Email: "invalid", Password: "password123",
	}); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("RegisterCustomer: expected ErrInvalidInput, got %v", err)
	}
	if _, err := r.PlaceOrder(adminGraphQLContext(), model.PlaceOrderInput{
		OrderType: model.OrderTypeTakeaway,
		Items:     []*model.PlaceOrderItemInput{{ProductID: graphID(1), Quantity: 0}},
	}); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("PlaceOrder: expected ErrInvalidInput, got %v", err)
	}
	if _, err := r.CreateStaffUser(adminGraphQLContext(), model.CreateStaffUserInput{
		Email: "staff@example.com", Password: "password123", Role: "customer",
	}); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("CreateStaffUser: expected ErrInvalidInput, got %v", err)
	}

	q := &queryResolver{&Resolver{}}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if _, err := q.SalesReport(adminGraphQLContext(), start, start.Add(-time.Hour)); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("SalesReport: expected ErrInvalidInput, got %v", err)
	}
}

func TestValidateInputOptionalFields(t *testing.T) {
	optional := model.UpdatePurchaseOrderInput{ID: graphID(7)}
	if err := validateInput(optional); err != nil {
		t.Fatalf("omitted optional fields rejected: %v", err)
	}
	invalid := model.UpdateShopSettingsInput{PaymentMethods: []string{"bitcoin"}}
	if err := validateInput(invalid); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("unknown payment method: expected ErrInvalidInput, got %v", err)
	}
}
