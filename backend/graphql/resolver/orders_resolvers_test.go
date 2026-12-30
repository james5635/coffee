package resolver

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/service"
)

// fakeOrderService is a test double for service.OrderService used by the
// GraphQL resolver tests.
type fakeOrderService struct {
	placeOrderFn       func(context.Context, service.PlaceOrderInput) (service.OrderView, error)
	getOrderFn         func(context.Context, int64) (service.OrderView, error)
	prepQueueFn        func(context.Context, bool) ([]service.OrderView, error)
	lastIncludeReady   bool
	advanceStatusFn    func(context.Context, int64, string) (service.OrderView, error)
	completeOrderFn    func(context.Context, int64, *string) (service.OrderView, error)
	importReportDemoFn func(context.Context) error
}

func (f *fakeOrderService) PlaceOrder(ctx context.Context, input service.PlaceOrderInput) (service.OrderView, error) {
	if f.placeOrderFn != nil {
		return f.placeOrderFn(ctx, input)
	}
	return service.OrderView{}, nil
}

func (f *fakeOrderService) GetOrder(ctx context.Context, id int64) (service.OrderView, error) {
	if f.getOrderFn != nil {
		return f.getOrderFn(ctx, id)
	}
	return service.OrderView{}, nil
}

func (f *fakeOrderService) PreparationQueue(ctx context.Context, includeReady bool) ([]service.OrderView, error) {
	f.lastIncludeReady = includeReady
	if f.prepQueueFn != nil {
		return f.prepQueueFn(ctx, includeReady)
	}
	return nil, nil
}

func (f *fakeOrderService) AdvanceStatus(ctx context.Context, id int64, target string) (service.OrderView, error) {
	if f.advanceStatusFn != nil {
		return f.advanceStatusFn(ctx, id, target)
	}
	return service.OrderView{}, nil
}

func (f *fakeOrderService) CompleteOrder(ctx context.Context, id int64, forceReason *string) (service.OrderView, error) {
	if f.completeOrderFn != nil {
		return f.completeOrderFn(ctx, id, forceReason)
	}
	return service.OrderView{}, nil
}

func (f *fakeOrderService) ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]service.OrderView, error) {
	return nil, nil
}

func (f *fakeOrderService) MyOrders(ctx context.Context, pageSize, pageOffset int32) ([]service.OrderView, error) {
	return nil, nil
}

func (f *fakeOrderService) Receipt(ctx context.Context, id int64) (service.Receipt, error) {
	return service.Receipt{}, nil
}

func (f *fakeOrderService) ImportReportDemo(ctx context.Context) error {
	if f.importReportDemoFn != nil {
		return f.importReportDemoFn(ctx)
	}
	return nil
}

func TestCompleteOrderResolver(t *testing.T) {
	want := service.OrderView{Order: db.Order{
		ID:          42,
		OrderNumber: sql.NullInt64{Int64: 1042, Valid: true},
		Status:      service.OrderCompleted,
		Total:       "10.00",
	}}
	svc := &fakeOrderService{
		completeOrderFn: func(ctx context.Context, id int64, forceReason *string) (service.OrderView, error) {
			if id != 42 {
				return service.OrderView{}, errors.New("unexpected id")
			}
			return want, nil
		},
	}
	r := &mutationResolver{&Resolver{Ordering: svc}}

	got, err := r.CompleteOrder(context.Background(), graphID(42), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != graphID(42) || got.Status != "COMPLETED" {
		t.Errorf("got %+v, want order 42 completed", got)
	}
}

func TestCompleteOrderResolverMapsServiceErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"insufficient balance", service.ErrInsufficient, service.ErrInsufficient},
		{"forbidden", service.ErrForbidden, service.ErrForbidden},
		{"invalid state", service.ErrInvalidState, service.ErrInvalidState},
		{"not found", service.ErrNotFound, service.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeOrderService{
				completeOrderFn: func(context.Context, int64, *string) (service.OrderView, error) {
					return service.OrderView{}, tc.err
				},
			}
			r := &mutationResolver{&Resolver{Ordering: svc}}
			if _, err := r.CompleteOrder(context.Background(), graphID(1), nil); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPreparationQueueResolverForwardsIncludeReady(t *testing.T) {
	svc := &fakeOrderService{}
	r := &queryResolver{&Resolver{Ordering: svc}}
	include := true
	if _, err := r.PreparationQueue(context.Background(), &include); err != nil {
		t.Fatalf("PreparationQueue: %v", err)
	}
	if !svc.lastIncludeReady {
		t.Fatal("includeReady=true was not forwarded")
	}
	if _, err := r.PreparationQueue(context.Background(), nil); err != nil {
		t.Fatalf("PreparationQueue default: %v", err)
	}
	if svc.lastIncludeReady {
		t.Fatal("default includeReady should be false")
	}
}

func TestAdvanceOrderStatusResolverMapsInvalidState(t *testing.T) {
	svc := &fakeOrderService{
		advanceStatusFn: func(context.Context, int64, string) (service.OrderView, error) {
			return service.OrderView{}, service.ErrInvalidState
		},
	}
	r := &mutationResolver{&Resolver{Ordering: svc}}
	if _, err := r.AdvanceOrderStatus(context.Background(), graphID(1), "preparing"); !errors.Is(err, service.ErrInvalidState) {
		t.Fatalf("error = %v, want %v", err, service.ErrInvalidState)
	}
}

func (f *fakeOrderService) ApplyPromotion(ctx context.Context, id int64, code string) (service.OrderView, error) {
	return service.OrderView{}, nil
}

func (f *fakeOrderService) ApplyManualDiscount(ctx context.Context, id int64, amount, reason string) (service.OrderView, error) {
	return service.OrderView{}, nil
}
