package resolver

import (
	"context"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
)

type fakePurchasingService struct {
	service.InventoryService

	order         db.PurchaseOrder
	line          db.PurchaseOrderLine
	gotOrderSup   *int64
	gotOrderNotes *string
	gotLineQty    *string
	gotLineCost   *string
	gotPageSize   int32
	gotPageOff    int32
}

func (f *fakePurchasingService) GetPurchaseOrder(_ context.Context, id int64) (db.PurchaseOrder, error) {
	order := f.order
	order.ID = id
	return order, nil
}

func (f *fakePurchasingService) GetSupplier(_ context.Context, _ int64) (db.Supplier, error) {
	return db.Supplier{Name: "Supplier A"}, nil
}

func (f *fakePurchasingService) ListPurchaseOrderLines(_ context.Context, _ int64) ([]db.PurchaseOrderLine, error) {
	return nil, nil
}

func (f *fakePurchasingService) UpdatePurchaseOrder(_ context.Context, _ int64, supplierID *int64, notes *string) error {
	f.gotOrderSup = supplierID
	f.gotOrderNotes = notes
	return nil
}

func (f *fakePurchasingService) GetPurchaseOrderLine(_ context.Context, id int64) (db.PurchaseOrderLine, error) {
	line := f.line
	line.ID = id
	return line, nil
}

func (f *fakePurchasingService) UpdatePurchaseOrderLine(_ context.Context, _, _ int64, quantity, unitCost *string) error {
	f.gotLineQty = quantity
	f.gotLineCost = unitCost
	return nil
}

func (f *fakePurchasingService) ListPurchaseOrders(_ context.Context, pageSize, pageOffset int32) ([]db.PurchaseOrder, error) {
	f.gotPageSize = pageSize
	f.gotPageOff = pageOffset
	return []db.PurchaseOrder{f.order}, nil
}

func adminGraphQLContext() context.Context {
	return utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"admin"}, nil))
}

func strPtr(value string) *string { return &value }
func i32Ptr(value int32) *int32   { return &value }

// Covers BR-PUR-03: optional GraphQL update fields stay nil for the service to merge.
func TestUpdatePurchaseOrderResolverPreservesOmittedFields(t *testing.T) {
	svc := &fakePurchasingService{
		order: db.PurchaseOrder{ID: 7, SupplierID: 3, Notes: "Kept notes", Status: "draft"},
	}
	r := &mutationResolver{&Resolver{Inventory: svc}}
	ctx := adminGraphQLContext()

	got, err := r.UpdatePurchaseOrder(ctx, model.UpdatePurchaseOrderInput{ID: graphID(7)})
	if err != nil {
		t.Fatalf("UpdatePurchaseOrder: %v", err)
	}
	if svc.gotOrderSup != nil || svc.gotOrderNotes != nil {
		t.Fatalf("omitted fields should stay nil, got supplier=%v notes=%v", svc.gotOrderSup, svc.gotOrderNotes)
	}
	if got.PurchaseOrder.Notes != "Kept notes" {
		t.Errorf("notes = %q, want Kept notes", got.PurchaseOrder.Notes)
	}

	if _, err := r.UpdatePurchaseOrder(ctx, model.UpdatePurchaseOrderInput{
		ID: graphID(7), Notes: strPtr("Updated"),
	}); err != nil {
		t.Fatalf("UpdatePurchaseOrder with notes: %v", err)
	}
	if svc.gotOrderSup != nil || svc.gotOrderNotes == nil || *svc.gotOrderNotes != "Updated" {
		t.Fatalf("got supplier=%v notes=%v, want nil supplier and Updated notes", svc.gotOrderSup, svc.gotOrderNotes)
	}
}

// Covers BR-PUR-03: omitted line quantity/cost are not passed as empty strings.
func TestUpdatePurchaseOrderLineResolverPreservesOmittedFields(t *testing.T) {
	svc := &fakePurchasingService{
		line: db.PurchaseOrderLine{ID: 9, PurchaseOrderID: 7, Quantity: "10.000", UnitCost: "0.0250"},
	}
	r := &mutationResolver{&Resolver{Inventory: svc}}

	if _, err := r.UpdatePurchaseOrderLine(adminGraphQLContext(), model.UpdatePurchaseOrderLineInput{
		ID: graphID(9), PurchaseOrderID: graphID(7), Quantity: strPtr("12.500"),
	}); err != nil {
		t.Fatalf("UpdatePurchaseOrderLine: %v", err)
	}
	if svc.gotLineQty == nil || *svc.gotLineQty != "12.500" || svc.gotLineCost != nil {
		t.Fatalf("got quantity=%v cost=%v, want 12.500 and nil cost", svc.gotLineQty, svc.gotLineCost)
	}
}

func TestPurchaseOrdersResolverForwardsPagination(t *testing.T) {
	svc := &fakePurchasingService{order: db.PurchaseOrder{ID: 1, Status: "draft"}}
	r := &queryResolver{&Resolver{Inventory: svc}}
	ctx := adminGraphQLContext()

	if _, err := r.PurchaseOrders(ctx, nil, nil); err != nil {
		t.Fatalf("PurchaseOrders defaults: %v", err)
	}
	if svc.gotPageSize != 0 || svc.gotPageOff != 0 {
		t.Errorf("default pagination = (%d, %d), want (0, 0)", svc.gotPageSize, svc.gotPageOff)
	}

	if _, err := r.PurchaseOrders(ctx, i32Ptr(100), i32Ptr(100)); err != nil {
		t.Fatalf("PurchaseOrders paged: %v", err)
	}
	if svc.gotPageSize != 100 || svc.gotPageOff != 100 {
		t.Errorf("pagination = (%d, %d), want (100, 100)", svc.gotPageSize, svc.gotPageOff)
	}
}
