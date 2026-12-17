package resolver

import (
	"context"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

func graphPurchaseOrder(order db.PurchaseOrder, supplierName string, lines []*model.PurchaseOrderLine) *model.PurchaseOrder {
	status := model.PurchaseOrderStatus(order.Status)
	return &model.PurchaseOrder{
		ID:           graphID(order.ID),
		SupplierID:   graphID(order.SupplierID),
		SupplierName: supplierName,
		Status:       status,
		Notes:        order.Notes,
		OrderedAt:    nullableTime(order.OrderedAt),
		ReceivedAt:   nullableTime(order.ReceivedAt),
		CancelledAt:  nullableTime(order.CancelledAt),
		CreatedBy:    nullableID(order.CreatedBy),
		CreatedAt:    order.CreatedAt,
		UpdatedAt:    order.UpdatedAt,
		Lines:        lines,
	}
}

func graphPurchaseOrderLine(line db.PurchaseOrderLine, ingredientName string) *model.PurchaseOrderLine {
	return &model.PurchaseOrderLine{
		ID:               graphID(line.ID),
		InventoryItemID:  graphID(line.InventoryItemID),
		IngredientName:   ingredientName,
		Quantity:         line.Quantity,
		ReceivedQuantity: line.ReceivedQuantity,
		UnitCost:         line.UnitCost,
	}
}

// purchaseOrder loads a purchase order with its supplier name and lines.
func (r *Resolver) purchaseOrder(ctx context.Context, id int64) (*model.PurchaseOrder, error) {
	return r.purchaseOrderPayload(ctx, id)
}

func (r *Resolver) purchaseOrderPayload(ctx context.Context, id int64) (*model.PurchaseOrder, error) {
	order, err := r.Inventory.GetPurchaseOrder(ctx, id)
	if err != nil {
		return nil, err
	}
	supplierName := ""
	if supplier, err := r.Inventory.GetSupplier(ctx, order.SupplierID); err == nil {
		supplierName = supplier.Name
	}
	lines, err := r.Inventory.ListPurchaseOrderLines(ctx, id)
	if err != nil {
		return nil, err
	}
	lineModels := make([]*model.PurchaseOrderLine, 0, len(lines))
	for _, line := range lines {
		ingredientName := ""
		if item, err := r.Inventory.GetItem(ctx, line.InventoryItemID); err == nil {
			ingredientName = item.Name
		}
		lineModels = append(lineModels, graphPurchaseOrderLine(line, ingredientName))
	}
	return graphPurchaseOrder(order, supplierName, lineModels), nil
}
