package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/testutil"
)

// TestConcurrentPurchaseOrderReceiptsAddStockOnce covers the race where two
// simultaneous receipts both read the same received_quantity and each add
// the full delta. Locking the purchase order and its lines with FOR UPDATE
// serializes the check-and-update, so the second receipt sees the first's
// committed received_quantity and adds no further stock (BR-GEN-06).
func TestConcurrentPurchaseOrderReceiptsAddStockOnce(t *testing.T) {
	ctx := context.Background()
	conn := testutil.Postgres(t)
	p := &Postgres{conn: conn, queries: db.New(conn)}

	suffix := time.Now().UnixNano()
	supplier, err := p.CreateSupplier(ctx, db.CreateSupplierParams{Name: fmt.Sprintf("Concurrency Supplier %d", suffix)})
	if err != nil {
		t.Fatalf("CreateSupplier: %v", err)
	}
	item, err := p.CreateItem(ctx, db.CreateInventoryItemParams{
		Name: fmt.Sprintf("Concurrency Beans %d", suffix), Unit: "g", LowStockThreshold: "0",
	})
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}
	order, err := p.CreatePurchaseOrder(ctx, db.CreatePurchaseOrderParams{
		SupplierID: supplier.ID, Notes: "concurrency",
	})
	if err != nil {
		t.Fatalf("CreatePurchaseOrder: %v", err)
	}
	line, err := p.CreatePurchaseOrderLine(ctx, db.CreatePurchaseOrderLineParams{
		PurchaseOrderID: order.ID, InventoryItemID: item.ID, Quantity: "10.000", UnitCost: "0.0100",
	})
	if err != nil {
		t.Fatalf("CreatePurchaseOrderLine: %v", err)
	}
	if err := p.UpdatePurchaseOrderStatus(ctx, order.ID, "ordered"); err != nil {
		t.Fatalf("order purchase order: %v", err)
	}

	// Both receipts request the full quantity, as if two staff members
	// submitted the same receipt at the same time.
	receive := func() error {
		return p.WithinReceivingTx(ctx, func(tx ReceivingTx) error {
			if _, err := tx.GetPurchaseOrderForUpdate(ctx, order.ID); err != nil {
				return err
			}
			lines, err := tx.ListPurchaseOrderLinesForUpdate(ctx, order.ID)
			if err != nil {
				return err
			}
			for _, l := range lines {
				if l.ID != line.ID {
					continue
				}
				if l.ReceivedQuantity == "10.000" {
					return nil // already received by the concurrent receipt
				}
				if _, err := tx.AddStockMovement(ctx, db.AddStockMovementParams{
					ID: item.ID, Quantity: "10.000", Reason: "purchase", Note: "concurrency receipt",
				}); err != nil {
					return err
				}
				return tx.ReceivePurchaseOrderLine(ctx, db.ReceivePurchaseOrderLineParams{
					ID: l.ID, PurchaseOrderID: order.ID, ReceivedQuantity: "10.000",
				})
			}
			return fmt.Errorf("purchase order line %d not found", line.ID)
		})
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = receive()
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent receive: %v", err)
		}
	}

	lines, err := p.ListPurchaseOrderLines(ctx, order.ID)
	if err != nil {
		t.Fatalf("ListPurchaseOrderLines: %v", err)
	}
	if len(lines) != 1 || lines[0].ReceivedQuantity != "10.000" {
		t.Fatalf("received quantity = %+v, want 10.000", lines)
	}
	movements, err := p.ListStockMovements(ctx, item.ID, 10)
	if err != nil {
		t.Fatalf("ListStockMovements: %v", err)
	}
	purchaseMovements := 0
	for _, m := range movements {
		if m.Reason == "purchase" {
			purchaseMovements++
		}
	}
	if purchaseMovements != 1 {
		t.Fatalf("purchase stock movements = %d, want 1", purchaseMovements)
	}
}
