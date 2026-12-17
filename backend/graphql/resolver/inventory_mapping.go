package resolver

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

// parseStock3 parses a 3-decimal stock quantity string into thousandths.
func parseStock3(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("empty quantity")
	}
	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = value[1:]
	} else if strings.HasPrefix(value, "+") {
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, fmt.Errorf("invalid quantity %q", value)
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid quantity %q", value)
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
		if len(frac) > 3 {
			return 0, fmt.Errorf("quantity %q has more than three decimal places", value)
		}
		for _, r := range frac {
			if r < '0' || r > '9' {
				return 0, fmt.Errorf("invalid quantity %q", value)
			}
		}
	}
	frac += strings.Repeat("0", 3-len(frac))
	n, err := strconv.ParseInt(parts[0]+frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quantity %q", value)
	}
	if negative {
		n = -n
	}
	return n, nil
}

func graphInventoryItem(item db.InventoryItem) *model.InventoryItem {
	lowStock := false
	if qty, err := parseStock3(item.Quantity); err == nil {
		if threshold, err := parseStock3(item.LowStockThreshold); err == nil {
			lowStock = qty <= threshold
		}
	}
	return &model.InventoryItem{
		ID:                graphID(item.ID),
		Name:              item.Name,
		Unit:              item.Unit,
		Quantity:          item.Quantity,
		LowStockThreshold: item.LowStockThreshold,
		UnitCost:          nullableString(item.UnitCost),
		SupplierID:        nullableID(item.SupplierID),
		IsActive:          item.IsActive,
		IsLowStock:        lowStock,
		UpdatedAt:         item.UpdatedAt,
	}
}

func graphInventoryItemRow(row db.ListInventoryItemsRow) *model.InventoryItem {
	lowStock := false
	if qty, err := parseStock3(row.Quantity); err == nil {
		if threshold, err := parseStock3(row.LowStockThreshold); err == nil {
			lowStock = qty <= threshold
		}
	}
	return &model.InventoryItem{
		ID:                graphID(row.ID),
		Name:              row.Name,
		Unit:              row.Unit,
		Quantity:          row.Quantity,
		LowStockThreshold: row.LowStockThreshold,
		UnitCost:          nullableString(row.UnitCost),
		SupplierID:        nullableID(row.SupplierID),
		SupplierName:      nullableString(row.SupplierName),
		IsActive:          row.IsActive,
		IsLowStock:        lowStock,
		UpdatedAt:         row.UpdatedAt,
	}
}

func graphLowStockRow(row db.ListLowStockInventoryRow) *model.InventoryItem {
	lowStock := false
	if qty, err := parseStock3(row.Quantity); err == nil {
		if threshold, err := parseStock3(row.LowStockThreshold); err == nil {
			lowStock = qty <= threshold
		}
	}
	return &model.InventoryItem{
		ID:                graphID(row.ID),
		Name:              row.Name,
		Unit:              row.Unit,
		Quantity:          row.Quantity,
		LowStockThreshold: row.LowStockThreshold,
		UnitCost:          nullableString(row.UnitCost),
		SupplierID:        nullableID(row.SupplierID),
		IsLowStock:        lowStock,
		UpdatedAt:         row.UpdatedAt,
	}
}

func graphStockMovement(m db.StockMovement) *model.StockMovement {
	reason := model.StockMovementReason(m.Reason)
	return &model.StockMovement{
		ID:              graphID(m.ID),
		InventoryItemID: graphID(m.InventoryItemID),
		QuantityDelta:   m.QuantityDelta,
		Reason:          reason,
		Note:            m.Note,
		RecordedBy:      nullableID(m.RecordedBy),
		CreatedAt:       m.CreatedAt,
	}
}

func graphStockMovementRow(m db.AddStockMovementRow) *model.StockMovement {
	reason := model.StockMovementReason(m.Reason)
	return &model.StockMovement{
		ID:              graphID(m.ID),
		InventoryItemID: graphID(m.InventoryItemID),
		QuantityDelta:   m.QuantityDelta,
		Reason:          reason,
		Note:            m.Note,
		RecordedBy:      nullableID(m.RecordedBy),
		CreatedAt:       m.CreatedAt,
	}
}

func graphSupplier(s db.Supplier) *model.Supplier {
	return &model.Supplier{
		ID:          graphID(s.ID),
		Name:        s.Name,
		ContactName: nullableString(s.ContactName),
		Email:       nullableString(s.Email),
		Phone:       nullableString(s.Phone),
		Notes:       s.Notes,
		IsActive:    s.IsActive,
		CreatedAt:   s.CreatedAt,
	}
}

func graphRecipeLine(r db.ListProductRecipesRow) *model.RecipeLine {
	return &model.RecipeLine{
		InventoryItemID:         graphID(r.InventoryItemID),
		IngredientName:          r.IngredientName,
		IngredientUnit:          r.IngredientUnit,
		Quantity:                r.Quantity,
		Yield:                   r.Yield,
		PreparationInstructions: r.PreparationInstructions,
	}
}

// graphStockReason maps stored reasons to the GraphQL enum; the legacy
// "correction" reason is surfaced as ADJUSTMENT.
func graphStockReason(reason string) model.StockMovementReason {
	if reason == "correction" {
		return model.StockMovementReasonAdjustment
	}
	return model.StockMovementReason(strings.ToUpper(reason))
}
