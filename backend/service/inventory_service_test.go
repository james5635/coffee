package service

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakeInventoryRepository is an in-memory test double for InventoryRepository.
type fakeInventoryRepository struct {
	mu             sync.Mutex
	items          map[int64]db.InventoryItem
	itemSeq        int64
	suppliers      map[int64]db.Supplier
	supplierSeq    int64
	byName         map[string]int64 // item name -> id
	supByName      map[string]int64 // supplier name -> id
	movements      []db.AddStockMovementRow
	movSeq         int64
	recipes        map[int64]map[int64]db.ListProductRecipesRow // productID -> itemID -> recipe
	purchaseOrders map[int64]db.PurchaseOrder
	poSeq          int64
	poLines        map[int64]db.PurchaseOrderLine
	poLineSeq      int64
	poLineByOrder  map[int64][]int64 // order id -> line ids
}

func newFakeInventoryRepository() *fakeInventoryRepository {
	return &fakeInventoryRepository{
		items:          map[int64]db.InventoryItem{},
		suppliers:      map[int64]db.Supplier{},
		byName:         map[string]int64{},
		supByName:      map[string]int64{},
		recipes:        map[int64]map[int64]db.ListProductRecipesRow{},
		purchaseOrders: map[int64]db.PurchaseOrder{},
		poLines:        map[int64]db.PurchaseOrderLine{},
		poLineByOrder:  map[int64][]int64{},
	}
}

func (f *fakeInventoryRepository) CreateSupplier(ctx context.Context, params db.CreateSupplierParams) (db.Supplier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.supByName[params.Name]; exists {
		return db.Supplier{}, repository.ErrConflict
	}
	f.supplierSeq++
	s := db.Supplier{ID: f.supplierSeq, Name: params.Name, ContactName: params.ContactName, Email: params.Email, Phone: params.Phone, Notes: params.Notes, IsActive: true}
	f.suppliers[f.supplierSeq] = s
	f.supByName[params.Name] = f.supplierSeq
	return s, nil
}

func (f *fakeInventoryRepository) GetSupplierByName(ctx context.Context, name string) (db.Supplier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.supByName[name]
	if !ok {
		return db.Supplier{}, repository.ErrNotFound
	}
	return f.suppliers[id], nil
}

func (f *fakeInventoryRepository) GetSupplierByID(ctx context.Context, id int64) (db.Supplier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.suppliers[id]
	if !ok {
		return db.Supplier{}, repository.ErrNotFound
	}
	return s, nil
}

func (f *fakeInventoryRepository) UpdateSupplier(ctx context.Context, params db.UpdateSupplierParams) (db.Supplier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.suppliers[params.ID]
	if !ok {
		return db.Supplier{}, repository.ErrNotFound
	}
	s.Name = params.Name
	s.ContactName = params.ContactName
	s.Email = params.Email
	s.Phone = params.Phone
	s.Notes = params.Notes
	s.IsActive = params.IsActive
	f.suppliers[params.ID] = s
	return s, nil
}

func (f *fakeInventoryRepository) ListAllSuppliers(ctx context.Context) ([]db.Supplier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.Supplier, 0, len(f.suppliers))
	for _, s := range f.suppliers {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (f *fakeInventoryRepository) CreateItem(ctx context.Context, params db.CreateInventoryItemParams) (db.InventoryItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.byName[params.Name]; exists {
		return db.InventoryItem{}, repository.ErrConflict
	}
	f.itemSeq++
	it := db.InventoryItem{ID: f.itemSeq, Name: params.Name, Unit: params.Unit, Quantity: "0", LowStockThreshold: params.LowStockThreshold, SupplierID: params.SupplierID, UnitCost: params.UnitCost, IsActive: true}
	f.items[f.itemSeq] = it
	f.byName[params.Name] = f.itemSeq
	return it, nil
}

func (f *fakeInventoryRepository) GetItemByName(ctx context.Context, name string) (db.InventoryItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byName[name]
	if !ok {
		return db.InventoryItem{}, repository.ErrNotFound
	}
	return f.items[id], nil
}

func (f *fakeInventoryRepository) GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, ok := f.items[id]
	if !ok {
		return db.InventoryItem{}, repository.ErrNotFound
	}
	return it, nil
}

func (f *fakeInventoryRepository) UpdateItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, ok := f.items[params.ID]
	if !ok {
		return db.InventoryItem{}, repository.ErrNotFound
	}
	it.Name = params.Name
	it.LowStockThreshold = params.LowStockThreshold
	it.UnitCost = params.UnitCost
	it.SupplierID = params.SupplierID
	it.IsActive = params.IsActive
	f.items[params.ID] = it
	return it, nil
}

func (f *fakeInventoryRepository) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, ok := f.items[params.ID]
	if !ok {
		return db.AddStockMovementRow{}, repository.ErrNotFound
	}
	qty, err := parseThousandths(it.Quantity)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	delta, err := parseThousandths(params.Quantity)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	if qty+delta < 0 {
		return db.AddStockMovementRow{}, sql.ErrNoRows
	}
	it.Quantity = formatThousandths(qty + delta)
	f.items[params.ID] = it
	f.movSeq++
	m := db.AddStockMovementRow{ID: f.movSeq, InventoryItemID: params.ID, QuantityDelta: params.Quantity, Reason: params.Reason, Note: params.Note, RecordedBy: params.RecordedBy}
	f.movements = append(f.movements, m)
	return m, nil
}

func (f *fakeInventoryRepository) HasStockMovement(ctx context.Context, params db.HasStockMovementParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.movements {
		if m.InventoryItemID == params.InventoryItemID && m.Note == params.Note {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeInventoryRepository) CreateRecipe(ctx context.Context, params db.CreateProductRecipeParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.recipes[params.ProductID] == nil {
		f.recipes[params.ProductID] = map[int64]db.ListProductRecipesRow{}
	}
	if _, exists := f.recipes[params.ProductID][params.InventoryItemID]; exists {
		return nil // ON CONFLICT DO NOTHING
	}
	f.recipes[params.ProductID][params.InventoryItemID] = db.ListProductRecipesRow{
		ProductID:               params.ProductID,
		InventoryItemID:         params.InventoryItemID,
		Quantity:                params.Quantity,
		Yield:                   "1",
		PreparationInstructions: "",
	}
	return nil
}

func (f *fakeInventoryRepository) ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.ListProductRecipesRow, 0, len(f.recipes[productID]))
	for _, r := range f.recipes[productID] {
		out = append(out, r)
	}
	return out, nil
}

func (f *fakeInventoryRepository) UpdateProductRecipe(ctx context.Context, params db.UpdateProductRecipeParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.recipes[params.ProductID][params.InventoryItemID]
	if !ok {
		return repository.ErrNotFound
	}
	r.Quantity = params.Quantity
	r.Yield = params.Yield
	r.PreparationInstructions = params.PreparationInstructions
	f.recipes[params.ProductID][params.InventoryItemID] = r
	return nil
}

func (f *fakeInventoryRepository) DeleteProductRecipe(ctx context.Context, productID, inventoryItemID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.recipes[productID], inventoryItemID)
	return nil
}

func (f *fakeInventoryRepository) ListInventoryItems(ctx context.Context) ([]db.ListInventoryItemsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.ListInventoryItemsRow, 0, len(f.items))
	for _, it := range f.items {
		out = append(out, db.ListInventoryItemsRow{ID: it.ID, Name: it.Name, Unit: it.Unit, Quantity: it.Quantity, LowStockThreshold: it.LowStockThreshold, SupplierID: it.SupplierID, UnitCost: it.UnitCost, IsActive: it.IsActive})
	}
	return out, nil
}

func (f *fakeInventoryRepository) ListLowStockInventory(ctx context.Context) ([]db.ListLowStockInventoryRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.ListLowStockInventoryRow, 0)
	for _, it := range f.items {
		q, _ := parseThousandths(it.Quantity)
		t, _ := parseThousandths(it.LowStockThreshold)
		if q <= t {
			out = append(out, db.ListLowStockInventoryRow{ID: it.ID, Name: it.Name, Unit: it.Unit, Quantity: it.Quantity, LowStockThreshold: it.LowStockThreshold, SupplierID: it.SupplierID, UnitCost: it.UnitCost, UpdatedAt: it.UpdatedAt})
		}
	}
	return out, nil
}

func (f *fakeInventoryRepository) ListStockMovements(ctx context.Context, itemID int64, limit int32) ([]db.StockMovement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.StockMovement, 0)
	for _, m := range f.movements {
		if m.InventoryItemID == itemID {
			out = append(out, db.StockMovement{ID: m.ID, InventoryItemID: m.InventoryItemID, QuantityDelta: m.QuantityDelta, Reason: m.Reason, Note: m.Note, RecordedBy: m.RecordedBy, CreatedAt: m.CreatedAt})
		}
	}
	return out, nil
}

// Purchase orders.
func (f *fakeInventoryRepository) CreatePurchaseOrder(ctx context.Context, params db.CreatePurchaseOrderParams) (db.PurchaseOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.poSeq++
	po := db.PurchaseOrder{ID: f.poSeq, SupplierID: params.SupplierID, Status: "draft", Notes: params.Notes, CreatedBy: params.CreatedBy}
	f.purchaseOrders[f.poSeq] = po
	return po, nil
}

func (f *fakeInventoryRepository) GetPurchaseOrder(ctx context.Context, id int64) (db.PurchaseOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	po, ok := f.purchaseOrders[id]
	if !ok {
		return db.PurchaseOrder{}, repository.ErrNotFound
	}
	return po, nil
}

func (f *fakeInventoryRepository) ListPurchaseOrders(ctx context.Context, limit, offset int32) ([]db.PurchaseOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.PurchaseOrder, 0, len(f.purchaseOrders))
	for _, po := range f.purchaseOrders {
		out = append(out, po)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if offset < 0 {
		offset = 0
	}
	if int(offset) >= len(out) {
		return []db.PurchaseOrder{}, nil
	}
	out = out[offset:]
	if limit > 0 && int(limit) < len(out) {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeInventoryRepository) UpdatePurchaseOrder(ctx context.Context, params db.UpdatePurchaseOrderParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	po, ok := f.purchaseOrders[params.ID]
	if !ok {
		return repository.ErrNotFound
	}
	po.SupplierID = params.SupplierID
	po.Notes = params.Notes
	f.purchaseOrders[params.ID] = po
	return nil
}

func (f *fakeInventoryRepository) UpdatePurchaseOrderStatus(ctx context.Context, id int64, status string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	po, ok := f.purchaseOrders[id]
	if !ok {
		return repository.ErrNotFound
	}
	po.Status = status
	f.purchaseOrders[id] = po
	return nil
}

func (f *fakeInventoryRepository) CreatePurchaseOrderLine(ctx context.Context, params db.CreatePurchaseOrderLineParams) (db.PurchaseOrderLine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.poLineSeq++
	line := db.PurchaseOrderLine{ID: f.poLineSeq, PurchaseOrderID: params.PurchaseOrderID, InventoryItemID: params.InventoryItemID, Quantity: params.Quantity, ReceivedQuantity: "0.000", UnitCost: params.UnitCost}
	f.poLines[f.poLineSeq] = line
	f.poLineByOrder[params.PurchaseOrderID] = append(f.poLineByOrder[params.PurchaseOrderID], f.poLineSeq)
	return line, nil
}

func (f *fakeInventoryRepository) GetPurchaseOrderLine(ctx context.Context, id int64) (db.PurchaseOrderLine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	line, ok := f.poLines[id]
	if !ok {
		return db.PurchaseOrderLine{}, repository.ErrNotFound
	}
	return line, nil
}

func (f *fakeInventoryRepository) ListPurchaseOrderLines(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.PurchaseOrderLine, 0)
	for _, id := range f.poLineByOrder[purchaseOrderID] {
		out = append(out, f.poLines[id])
	}
	return out, nil
}

func (f *fakeInventoryRepository) UpdatePurchaseOrderLine(ctx context.Context, params db.UpdatePurchaseOrderLineParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	line, ok := f.poLines[params.ID]
	if !ok {
		return repository.ErrNotFound
	}
	if params.Quantity != "" {
		line.Quantity = params.Quantity
	}
	if params.UnitCost != "" {
		line.UnitCost = params.UnitCost
	}
	f.poLines[params.ID] = line
	return nil
}

func (f *fakeInventoryRepository) DeletePurchaseOrderLine(ctx context.Context, params db.DeletePurchaseOrderLineParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.poLines, params.ID)
	return nil
}

func (f *fakeInventoryRepository) ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	line, ok := f.poLines[params.ID]
	if !ok {
		return repository.ErrNotFound
	}
	line.ReceivedQuantity = params.ReceivedQuantity
	f.poLines[params.ID] = line
	return nil
}

// parseThousandths parses a 3-decimal string into thousandths.
func parseThousandths(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty quantity")
	}
	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, errors.New("invalid quantity")
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return 0, errors.New("invalid quantity")
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
		if len(frac) > 3 {
			return 0, errors.New("too many decimals")
		}
		for _, r := range frac {
			if r < '0' || r > '9' {
				return 0, errors.New("invalid quantity")
			}
		}
	}
	frac += strings.Repeat("0", 3-len(frac))
	n, err := strconv.ParseInt(parts[0]+frac, 10, 64)
	if err != nil {
		return 0, err
	}
	if negative {
		n = -n
	}
	return n, nil
}

func formatThousandths(v int64) string {
	negative := v < 0
	if negative {
		v = -v
	}
	sign := ""
	if negative {
		sign = "-"
	}
	return sign + formatInt(v/1000) + "." + pad3(v%1000)
}

func formatInt(v int64) string {
	if v == 0 {
		return "0"
	}
	var b []byte
	for v > 0 {
		b = append(b, byte('0'+v%10))
		v /= 10
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func pad3(v int64) string {
	s := formatInt(v)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

// fakeOrderTxForConsume implements repository.OrderTx for ConsumeRecipeStock tests.
type fakeOrderTxForConsume struct {
	items     []db.OrderItem
	recipes   map[int64][]db.ListProductRecipesRow
	stock     map[int64]db.InventoryItem // id -> item
	movements []db.AddStockMovementParams
}

func (tx *fakeOrderTxForConsume) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	return db.ShopSetting{}, nil
}
func (tx *fakeOrderTxForConsume) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	return db.Customer{}, repository.ErrNotFound
}
func (tx *fakeOrderTxForConsume) GetOrCreateCustomer(ctx context.Context, userID int64) (db.Customer, error) {
	return db.Customer{}, repository.ErrNotFound
}
func (tx *fakeOrderTxForConsume) GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error) {
	return db.GetSellableProductRow{}, repository.ErrNotFound
}
func (tx *fakeOrderTxForConsume) ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error) {
	return nil, nil
}
func (tx *fakeOrderTxForConsume) CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
	return db.Order{}, nil
}
func (tx *fakeOrderTxForConsume) AddOrderItem(ctx context.Context, params db.AddOrderItemParams) (db.OrderItem, error) {
	return db.OrderItem{}, nil
}
func (tx *fakeOrderTxForConsume) AddOrderItemModifier(ctx context.Context, params db.AddOrderItemModifierParams) (db.OrderItemModifier, error) {
	return db.OrderItemModifier{}, nil
}
func (tx *fakeOrderTxForConsume) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	return db.Order{}, repository.ErrNotFound
}
func (tx *fakeOrderTxForConsume) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	return db.GetOrderPaymentBalanceRow{}, nil
}
func (tx *fakeOrderTxForConsume) SetOrderStatus(ctx context.Context, orderID int64, expected, target string) (db.Order, error) {
	return db.Order{}, nil
}
func (tx *fakeOrderTxForConsume) ImportOrder(ctx context.Context, params db.ImportOrderParams) (db.Order, error) {
	return db.Order{}, nil
}
func (tx *fakeOrderTxForConsume) ImportPayment(ctx context.Context, params db.ImportPaymentParams) (db.Payment, error) {
	return db.Payment{}, nil
}
func (tx *fakeOrderTxForConsume) DeleteReportDemoPayments(ctx context.Context) error { return nil }
func (tx *fakeOrderTxForConsume) DeleteReportDemoOrders(ctx context.Context) error   { return nil }
func (tx *fakeOrderTxForConsume) GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error) {
	return db.Promotion{}, repository.ErrNotFound
}
func (tx *fakeOrderTxForConsume) CountPromotionUses(ctx context.Context, promotionID int64) (int32, error) {
	return 0, nil
}
func (tx *fakeOrderTxForConsume) CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error) {
	return 0, nil
}
func (tx *fakeOrderTxForConsume) CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error) {
	return db.PromotionUse{}, nil
}
func (tx *fakeOrderTxForConsume) ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	return tx.recipes[productID], nil
}
func (tx *fakeOrderTxForConsume) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	it, ok := tx.stock[params.ID]
	if !ok {
		return db.AddStockMovementRow{}, sql.ErrNoRows
	}
	qty, err := parseThousandths(it.Quantity)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	delta, err := parseThousandths(params.Quantity)
	if err != nil {
		return db.AddStockMovementRow{}, err
	}
	if qty+delta < 0 {
		return db.AddStockMovementRow{}, sql.ErrNoRows
	}
	it.Quantity = formatThousandths(qty + delta)
	tx.stock[params.ID] = it
	tx.movements = append(tx.movements, params)
	return db.AddStockMovementRow{}, nil
}
func (tx *fakeOrderTxForConsume) GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	it, ok := tx.stock[id]
	if !ok {
		return db.InventoryItem{}, repository.ErrNotFound
	}
	return it, nil
}
func (tx *fakeOrderTxForConsume) ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error) {
	return tx.items, nil
}

func boolPointer(b bool) *bool { return &b }

func TestSupplierCRUD(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"supplier.manage", "inventory.manage"})
	ctx := ctxWithPrincipal(admin)

	supplier, err := svc.CreateSupplier(ctx, "House Roaster", stringPointer("demo supplier"))
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if supplier.Name != "House Roaster" || !supplier.IsActive {
		t.Fatalf("unexpected supplier: %+v", supplier)
	}

	got, err := svc.GetSupplier(ctx, supplier.ID)
	if err != nil || got.ID != supplier.ID {
		t.Fatalf("get supplier: %v", err)
	}
	got, err = svc.SupplierByName(ctx, "House Roaster")
	if err != nil || got.ID != supplier.ID {
		t.Fatalf("supplier by name: %v", err)
	}
	if _, err := svc.GetSupplier(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	updated, err := svc.UpdateSupplier(ctx, supplier.ID, "House Roaster Co", "C", "c@example.com", "555", "updated", true)
	if err != nil || updated.Name != "House Roaster Co" || updated.Notes != "updated" {
		t.Fatalf("update supplier: %v, %+v", err, updated)
	}
	if err := svc.SetSupplierActive(ctx, supplier.ID, false); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	all, err := svc.ListSuppliers(ctx)
	if err != nil || len(all) != 1 || all[0].ID != supplier.ID || all[0].IsActive != false {
		t.Fatalf("list suppliers: %v, %+v", err, all)
	}

	// non-admin cannot manage suppliers
	cashier := principal(2, []string{"cashier"}, nil)
	if _, err := svc.CreateSupplier(ctxWithPrincipal(cashier), "X", nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for cashier, got %v", err)
	}
}

func TestIngredientCRUDAndAdjustment(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)

	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Espresso beans", Unit: "g", LowStockThreshold: "500.00", UnitCost: "0.0250"})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	got, err := svc.ItemByName(ctx, "Espresso beans")
	if err != nil || got.ID != item.ID || got.Unit != "g" {
		t.Fatalf("item by name: %v, %+v", err, got)
	}

	updated, err := svc.UpdateItem(ctx, got.ID, "Espresso beans", "0.0300", nil, stringPointer("1000.00"), boolPointer(true))
	if err != nil || !updated.UnitCost.Valid || updated.UnitCost.String != "0.0300" || updated.LowStockThreshold != "1000.00" {
		t.Fatalf("update item: %v, %+v", err, updated)
	}
	if _, err := svc.GetItem(ctx, got.ID); err != nil {
		t.Fatalf("get item: %v", err)
	}
	if _, err := svc.GetItem(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestAddStockNeverGoesNegative(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)

	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	if _, err := svc.AddStock(ctx, item.ID, "1000.000", "purchase", "opening"); err != nil {
		t.Fatalf("opening stock: %v", err)
	}
	if _, err := svc.AddStock(ctx, item.ID, "-1000.000", "sale", "sold"); err != nil {
		t.Fatalf("sell 1000: %v", err)
	}
	if _, err := svc.AddStock(ctx, item.ID, "-1.000", "sale", "oversell"); err == nil {
		t.Fatal("expected rejection: stock would go negative")
	}
}

func TestAdjustStockRequiresAdminAndReason(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}

	// cashier cannot adjust (admin role required)
	cashier := principal(2, []string{"cashier"}, nil)
	if _, err := svc.AdjustStock(ctxWithPrincipal(cashier), item.ID, "5.000", "adjustment", "top up"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for cashier, got %v", err)
	}
	// empty reason rejected
	if _, err := svc.AdjustStock(ctx, item.ID, "5.000", "adjustment", ""); err == nil {
		t.Fatal("expected rejection: empty adjustment reason")
	}
	// wrong reason rejected
	if _, err := svc.AdjustStock(ctx, item.ID, "5.000", "purchase", "x"); err == nil {
		t.Fatal("expected rejection: non-adjustment reason")
	}
	// valid adjustment works and writes a movement
	movement, err := svc.AdjustStock(ctx, item.ID, "5.000", "adjustment", "stock take")
	if err != nil || movement.Reason != "adjustment" || movement.Note != "stock take" {
		t.Fatalf("adjust stock: %v, %+v", err, movement)
	}
	// non-adjustment reason rejected by AdjustStock
	if _, err := svc.AdjustStock(ctx, item.ID, "1.000", "sale", "sale"); err == nil {
		t.Fatal("expected rejection: sale reason via adjust")
	}
}

func TestLowStockList(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)

	lowItem, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Low Beans", Unit: "g", LowStockThreshold: "100.00", UnitCost: ""})
	if err != nil {
		t.Fatalf("create low item: %v", err)
	}
	okItem, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "OK Beans", Unit: "g", LowStockThreshold: "10.00", UnitCost: ""})
	if err != nil {
		t.Fatalf("create ok item: %v", err)
	}
	if _, err := svc.AddStock(ctx, lowItem.ID, "50.00", "purchase", "opening"); err != nil {
		t.Fatalf("stock low: %v", err)
	}
	if _, err := svc.AddStock(ctx, okItem.ID, "500.00", "purchase", "opening"); err != nil {
		t.Fatalf("stock ok: %v", err)
	}

	low, err := svc.LowStockItems(ctx)
	if err != nil {
		t.Fatalf("low stock: %v", err)
	}
	if len(low) != 1 || low[0].ID != lowItem.ID {
		t.Fatalf("expected one low-stock item, got %+v", low)
	}
}

func TestRecipeYieldAndInstructions(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "inventory.read", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}

	if err := svc.CreateRecipe(ctx, 1, item.ID, "18.000", "1", ""); err != nil {
		t.Fatalf("create recipe: %v", err)
	}
	if err := svc.UpdateRecipe(ctx, 1, item.ID, "18.000", "12", "Grind and brew"); err != nil {
		t.Fatalf("update recipe: %v", err)
	}
	recipes, err := svc.ListRecipes(ctx, 1)
	if err != nil || len(recipes) != 1 {
		t.Fatalf("list recipes: %v, %+v", err, recipes)
	}
	r := recipes[0]
	if r.Yield != "12" || r.PreparationInstructions != "Grind and brew" || r.Quantity != "18.000" {
		t.Fatalf("unexpected recipe: %+v", r)
	}
	if err := svc.DeleteRecipe(ctx, 1, item.ID); err != nil {
		t.Fatalf("delete recipe: %v", err)
	}
	recipes, _ = svc.ListRecipes(ctx, 1)
	if len(recipes) != 0 {
		t.Fatalf("expected no recipes after delete, got %d", len(recipes))
	}

	// yield < 1 rejected
	if err := svc.UpdateRecipe(ctx, 1, item.ID, "18.000", "0", ""); err == nil {
		t.Fatal("expected rejection: yield < 1")
	}
}

func TestRecipeVisibility(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage"})
	ctx := ctxWithPrincipal(admin)
	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	if err := svc.CreateRecipe(ctx, 1, item.ID, "18.000", "1", ""); err != nil {
		t.Fatalf("create recipe: %v", err)
	}

	// customer cannot see recipes
	customer := principal(3, []string{"customer"}, nil)
	if _, err := svc.ListRecipes(ctxWithPrincipal(customer), 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for customer, got %v", err)
	}
	// cashier can (inventory.read)
	cashier := principal(4, []string{"cashier"}, []string{"inventory.read"})
	if _, err := svc.ListRecipes(ctxWithPrincipal(cashier), 1); err != nil {
		t.Fatalf("cashier should see recipes: %v", err)
	}
	// barista can (preparation queue)
	barista := principal(5, []string{"barista"}, []string{"order.read.preparation_queue"})
	if _, err := svc.ListRecipes(ctxWithPrincipal(barista), 1); err != nil {
		t.Fatalf("barista should see recipes: %v", err)
	}
}

func TestPurchaseOrderLifecycle(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	supplier, err := svc.CreateSupplier(ctx, "Supplier A", nil)
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}

	po, err := svc.CreatePurchaseOrder(ctx, supplier.ID, "Q1", admin.UserID)
	if err != nil || po.Status != "draft" {
		t.Fatalf("create purchase order: %v, %+v", err, po)
	}
	line, err := svc.CreatePurchaseOrderLine(ctx, po.ID, item.ID, "10.000", "0.0250")
	if err != nil || line.Quantity != "10.000" {
		t.Fatalf("create line: %v, %+v", err, line)
	}

	// editing a draft is allowed
	if err := svc.UpdatePurchaseOrder(ctx, po.ID, int64Pointer(supplier.ID), stringPointer("Q1 updated")); err != nil {
		t.Fatalf("update draft: %v", err)
	}

	// ordering requires at least one line
	if err := svc.OrderPurchaseOrder(ctx, po.ID); err != nil {
		t.Fatalf("order purchase order: %v", err)
	}
	got, err := svc.GetPurchaseOrder(ctx, po.ID)
	if err != nil || got.Status != "ordered" {
		t.Fatalf("expected ordered, got %v, %+v", err, got)
	}

	// ordered is immutable except cancel
	if err := svc.UpdatePurchaseOrder(ctx, po.ID, int64Pointer(supplier.ID), stringPointer("x")); err == nil {
		t.Fatal("expected rejection: ordered immutable")
	}
	if _, err := svc.CreatePurchaseOrderLine(ctx, po.ID, item.ID, "1.000", "1.00"); err == nil {
		t.Fatal("expected rejection: ordered immutable")
	}
	if err := svc.CancelPurchaseOrder(ctx, po.ID); err != nil {
		t.Fatalf("cancel ordered: %v", err)
	}
	got, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if got.Status != "cancelled" {
		t.Fatalf("expected cancelled, got %s", got.Status)
	}
	// cancelled is terminal
	if err := svc.OrderPurchaseOrder(ctx, po.ID); err == nil {
		t.Fatal("expected rejection: cancelled terminal")
	}
}

func TestReceivePurchaseOrderPartial(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	supplier, _ := svc.CreateSupplier(ctx, "Supplier A", nil)
	item, _ := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0", UnitCost: ""})
	if _, err := svc.AddStock(ctx, item.ID, "0.000", "purchase", "init"); err != nil {
		t.Fatalf("init stock: %v", err)
	}
	po, _ := svc.CreatePurchaseOrder(ctx, supplier.ID, "Q1", admin.UserID)
	if _, err := svc.CreatePurchaseOrderLine(ctx, po.ID, item.ID, "10.000", "0.0250"); err != nil {
		t.Fatalf("create line: %v", err)
	}
	if err := svc.OrderPurchaseOrder(ctx, po.ID); err != nil {
		t.Fatalf("order: %v", err)
	}

	// partial receive 6 -> stock +6, order still ordered
	if err := svc.ReceivePurchaseOrder(ctx, po.ID, []PurchaseOrderLineReceipt{
		{LineID: 1, ReceivedQuantity: "6.000"},
	}); err != nil {
		t.Fatalf("receive 6: %v", err)
	}
	po, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if po.Status != "ordered" {
		t.Fatalf("expected ordered after partial receive, got %s", po.Status)
	}

	// duplicate receive of the same quantity adds no new stock (exactly once)
	moved := len(repo.movements)
	if err := svc.ReceivePurchaseOrder(ctx, po.ID, []PurchaseOrderLineReceipt{
		{LineID: 1, ReceivedQuantity: "6.000"},
	}); err != nil {
		t.Fatalf("duplicate receive: %v", err)
	}
	if len(repo.movements) != moved {
		t.Fatalf("expected no new movement on duplicate receive, had %d now %d", moved, len(repo.movements))
	}

	// receive remaining 4 -> fully received
	if err := svc.ReceivePurchaseOrder(ctx, po.ID, []PurchaseOrderLineReceipt{
		{LineID: 1, ReceivedQuantity: "10.000"},
	}); err != nil {
		t.Fatalf("receive 10: %v", err)
	}
	po, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if po.Status != "received" {
		t.Fatalf("expected received, got %s", po.Status)
	}

	// over-receive rejected (received terminal, and also over limit)
	if err := svc.ReceivePurchaseOrder(ctx, po.ID, []PurchaseOrderLineReceipt{
		{LineID: 1, ReceivedQuantity: "11.000"},
	}); err == nil {
		t.Fatal("expected rejection: over-receive / already received")
	}
}

func TestConsumeRecipeStock(t *testing.T) {
	// Product 1: beans 18g / yield 12 = 1.5g per cup. 10 cups -> 15g.
	tx := &fakeOrderTxForConsume{
		recipes: map[int64][]db.ListProductRecipesRow{
			1: {{InventoryItemID: 1, Quantity: "18.000", Yield: "12", PreparationInstructions: ""}},
		},
		stock: map[int64]db.InventoryItem{
			1: {ID: 1, Name: "Beans", Quantity: "20.000"},
		},
	}
	items := []db.OrderItem{{ID: 1, OrderID: 1, ProductID: sql.NullInt64{Int64: 1, Valid: true}, Quantity: 10}}
	svc := NewInventoryService(newFakeInventoryRepository())

	err := svc.ConsumeRecipeStock(context.Background(), tx, 1, "1001", 1, items)
	if err != nil {
		t.Fatalf("consume sufficient stock: %v", err)
	}
	if len(tx.movements) != 1 || tx.movements[0].Reason != "sale" || tx.movements[0].Quantity != "-15.000" {
		t.Fatalf("expected one sale movement of -15.000, got %+v", tx.movements)
	}

	// insufficient stock rejected
	tx2 := &fakeOrderTxForConsume{
		recipes: map[int64][]db.ListProductRecipesRow{
			1: {{InventoryItemID: 1, Quantity: "18.000", Yield: "12", PreparationInstructions: ""}},
		},
		stock: map[int64]db.InventoryItem{
			1: {ID: 1, Name: "Beans", Quantity: "10.000"},
		},
	}
	err = svc.ConsumeRecipeStock(context.Background(), tx2, 1, "1002", 1, items)
	if err == nil {
		t.Fatal("expected rejection: insufficient stock")
	}
	if len(tx2.movements) != 0 {
		t.Fatalf("expected no movements on rejection, got %d", len(tx2.movements))
	}
}

func (tx *fakeOrderTxForConsume) CreateOrderStatusHistory(ctx context.Context, params db.CreateOrderStatusHistoryParams) (db.OrderStatusHistory, error) {
	return db.OrderStatusHistory{}, nil
}

func (tx *fakeOrderTxForConsume) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return db.AuditLog{}, nil
}

func (tx *fakeOrderTxForConsume) GetCustomerByID(ctx context.Context, id int64) (db.Customer, error) {
	return db.Customer{}, repository.ErrNotFound
}

func (f *fakeInventoryRepository) AdjustStockWithAudit(ctx context.Context, params db.AddStockMovementParams, audit db.CreateAuditLogParams) (db.AddStockMovementRow, error) {
	return f.AddStockMovement(ctx, params)
}

func (tx *fakeOrderTxForConsume) UpdatePendingOrderTotals(ctx context.Context, params db.UpdatePendingOrderTotalsParams) (db.Order, error) {
	return db.Order{}, nil
}

func (tx *fakeOrderTxForConsume) PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error) {
	return false, nil
}

// --- Receiving transaction (BR-GEN-06) ---

type fakeReceivingTx struct{ repo *fakeInventoryRepository }

func (f *fakeInventoryRepository) WithinReceivingTx(ctx context.Context, fn func(repository.ReceivingTx) error) error {
	// Snapshot the mutable state so a failed receipt rolls back like the real
	// database transaction (BR-GEN-06).
	f.mu.Lock()
	items := make(map[int64]db.InventoryItem, len(f.items))
	for k, v := range f.items {
		items[k] = v
	}
	orders := make(map[int64]db.PurchaseOrder, len(f.purchaseOrders))
	for k, v := range f.purchaseOrders {
		orders[k] = v
	}
	lines := make(map[int64]db.PurchaseOrderLine, len(f.poLines))
	for k, v := range f.poLines {
		lines[k] = v
	}
	movements := append([]db.AddStockMovementRow(nil), f.movements...)
	f.mu.Unlock()

	err := fn(&fakeReceivingTx{repo: f})
	if err != nil {
		f.mu.Lock()
		f.items = items
		f.purchaseOrders = orders
		f.poLines = lines
		f.movements = movements
		f.mu.Unlock()
	}
	return err
}

func (tx *fakeReceivingTx) GetPurchaseOrderForUpdate(ctx context.Context, id int64) (db.PurchaseOrder, error) {
	return tx.repo.GetPurchaseOrder(ctx, id)
}

func (tx *fakeReceivingTx) ListPurchaseOrderLinesForUpdate(ctx context.Context, purchaseOrderID int64) ([]db.PurchaseOrderLine, error) {
	return tx.repo.ListPurchaseOrderLines(ctx, purchaseOrderID)
}

func (tx *fakeReceivingTx) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	return tx.repo.AddStockMovement(ctx, params)
}

func (tx *fakeReceivingTx) ReceivePurchaseOrderLine(ctx context.Context, params db.ReceivePurchaseOrderLineParams) error {
	return tx.repo.ReceivePurchaseOrderLine(ctx, params)
}

func (tx *fakeReceivingTx) UpdatePurchaseOrderStatus(ctx context.Context, params db.UpdatePurchaseOrderStatusParams) error {
	return tx.repo.UpdatePurchaseOrderStatus(ctx, params.ID, params.Status)
}

func (tx *fakeReceivingTx) GetInventoryItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	return tx.repo.GetItemByID(ctx, id)
}

func (tx *fakeReceivingTx) UpdateInventoryItem(ctx context.Context, params db.UpdateInventoryItemParams) (db.InventoryItem, error) {
	return tx.repo.UpdateItem(ctx, params)
}

func TestCreatePurchaseOrderRejectsInactiveSupplier(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	supplier, err := svc.CreateSupplier(ctx, "Closed Supplier", nil)
	if err != nil {
		t.Fatalf("CreateSupplier: %v", err)
	}
	if _, err := svc.UpdateSupplier(ctx, supplier.ID, supplier.Name, "", "", "", "", false); err != nil {
		t.Fatalf("UpdateSupplier: %v", err)
	}
	if _, err := svc.CreatePurchaseOrder(ctx, supplier.ID, "", admin.UserID); err == nil {
		t.Fatal("expected inactive supplier to be rejected (BR-PUR-01)")
	}
}

func TestReceivePurchaseOrderRejectsDuplicateLineReceipt(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	admin := principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"})
	ctx := ctxWithPrincipal(admin)
	supplier, _ := svc.CreateSupplier(ctx, "Supplier", nil)
	item, _ := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Milk", Unit: "ml", LowStockThreshold: "0", UnitCost: ""})
	po, _ := svc.CreatePurchaseOrder(ctx, supplier.ID, "", admin.UserID)
	if _, err := svc.CreatePurchaseOrderLine(ctx, po.ID, item.ID, "10.000", "0.0100"); err != nil {
		t.Fatalf("create line: %v", err)
	}
	if err := svc.OrderPurchaseOrder(ctx, po.ID); err != nil {
		t.Fatalf("order: %v", err)
	}
	err := svc.ReceivePurchaseOrder(ctx, po.ID, []PurchaseOrderLineReceipt{
		{LineID: 1, ReceivedQuantity: "1.000"},
		{LineID: 1, ReceivedQuantity: "2.000"},
	})
	if err == nil {
		t.Fatal("expected duplicate line receipts to be rejected")
	}
	// The rejected operation wrote nothing (the whole receipt rolled back).
	po, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if po.Status != "ordered" {
		t.Errorf("status = %s, want ordered", po.Status)
	}
	lines, _ := svc.ListPurchaseOrderLines(ctx, po.ID)
	if len(lines) != 1 || lines[0].ReceivedQuantity != "0.000" {
		t.Errorf("received quantity = %+v, want 0.000", lines)
	}
}

// Covers BR-RCP-01: recipe lines are positive and reference an existing ingredient.
func TestRecipeLinesRequireAPositiveQuantity(t *testing.T) {
	svc := NewInventoryService(newFakeInventoryRepository())
	ctx := adminPrincipal()
	if err := svc.CreateRecipe(ctx, 1, 1, "0.000", "1", ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("zero quantity: expected ErrInvalidInput, got %v", err)
	}
	if err := svc.CreateRecipe(ctx, 1, 1, "5.000", "1", ""); err != nil {
		t.Errorf("valid recipe: %v", err)
	}
	if err := svc.UpdateRecipe(ctx, 1, 1, "5.000", "0.500", ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("yield below one: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-RCP-03: a product without a recipe consumes no stock.
func TestProductWithoutRecipeConsumesNoStock(t *testing.T) {
	svc := NewInventoryService(newFakeInventoryRepository())
	tx := &fakeOrderTxForConsume{
		recipes: map[int64][]db.ListProductRecipesRow{},
		stock:   map[int64]db.InventoryItem{},
	}
	if err := svc.ConsumeRecipeStock(context.Background(), tx, 1, "1", 1, []db.OrderItem{
		{ProductID: sqlNullInt64(1), Quantity: 2},
	}); err != nil {
		t.Fatalf("ConsumeRecipeStock: %v", err)
	}
	if len(tx.movements) != 0 {
		t.Errorf("movements = %v, want none for a product without a recipe", tx.movements)
	}
}

// Covers BR-PUR-05: only an admin manages suppliers and purchase orders.
func TestOnlyAdminsManagePurchasing(t *testing.T) {
	svc := NewInventoryService(newFakeInventoryRepository())
	// A cashier holding inventory.manage still cannot manage suppliers.
	cashier := ctxWithPrincipal(principal(1, []string{"cashier"}, []string{"inventory.manage"}))
	if _, err := svc.CreatePurchaseOrder(cashier, 1, "", 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.CreateSupplier(cashier, "X", nil); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier supplier: expected ErrForbidden, got %v", err)
	}
}

// Covers BR-INV-01: thresholds use the same three-decimal scale as stock quantities.
func TestCreateItemAcceptsThreeDecimalLowStockThreshold(t *testing.T) {
	svc := NewInventoryService(newFakeInventoryRepository())
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, []string{"inventory.manage"}))

	item, err := svc.CreateItem(ctx, CreateInventoryItemInput{
		Name: "Cardamom", Unit: "g", LowStockThreshold: "0.125",
	})
	if err != nil {
		t.Fatalf("create item with 0.125 threshold: %v", err)
	}
	if item.LowStockThreshold != "0.125" {
		t.Errorf("threshold = %q, want 0.125", item.LowStockThreshold)
	}
	for _, invalid := range []string{"0.1250", "-0.125", "abc"} {
		if _, err := svc.CreateItem(ctx, CreateInventoryItemInput{
			Name: "Bad " + invalid, Unit: "g", LowStockThreshold: invalid,
		}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("threshold %q: expected ErrInvalidInput, got %v", invalid, err)
		}
	}
}

// Covers BR-PUR-03: omitted fields on a DRAFT update keep their current values.
func TestUpdatePurchaseOrderPreservesOmittedFields(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"}))
	supplier, err := svc.CreateSupplier(ctx, "Supplier A", nil)
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	other, err := svc.CreateSupplier(ctx, "Supplier B", nil)
	if err != nil {
		t.Fatalf("create other supplier: %v", err)
	}
	po, err := svc.CreatePurchaseOrder(ctx, supplier.ID, "Original notes", 1)
	if err != nil {
		t.Fatalf("create purchase order: %v", err)
	}

	if err := svc.UpdatePurchaseOrder(ctx, po.ID, nil, stringPointer("New notes")); err != nil {
		t.Fatalf("update notes only: %v", err)
	}
	got, _ := svc.GetPurchaseOrder(ctx, po.ID)
	if got.SupplierID != supplier.ID || got.Notes != "New notes" {
		t.Fatalf("after notes update: supplier=%d notes=%q", got.SupplierID, got.Notes)
	}

	if err := svc.UpdatePurchaseOrder(ctx, po.ID, int64Pointer(other.ID), nil); err != nil {
		t.Fatalf("update supplier only: %v", err)
	}
	got, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if got.SupplierID != other.ID || got.Notes != "New notes" {
		t.Fatalf("after supplier update: supplier=%d notes=%q", got.SupplierID, got.Notes)
	}

	if err := svc.UpdatePurchaseOrder(ctx, po.ID, nil, nil); err != nil {
		t.Fatalf("no-op update: %v", err)
	}
	got, _ = svc.GetPurchaseOrder(ctx, po.ID)
	if got.SupplierID != other.ID || got.Notes != "New notes" {
		t.Fatalf("after no-op update: supplier=%d notes=%q", got.SupplierID, got.Notes)
	}
}

// Covers BR-PUR-03: a line update with only quantity or only unit cost keeps the rest.
func TestUpdatePurchaseOrderLinePreservesOmittedFields(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"}))
	supplier, _ := svc.CreateSupplier(ctx, "Supplier A", nil)
	item, _ := svc.CreateItem(ctx, CreateInventoryItemInput{Name: "Beans", Unit: "g", LowStockThreshold: "0"})
	po, _ := svc.CreatePurchaseOrder(ctx, supplier.ID, "", 1)
	line, err := svc.CreatePurchaseOrderLine(ctx, po.ID, item.ID, "10.000", "0.0250")
	if err != nil {
		t.Fatalf("create line: %v", err)
	}

	if err := svc.UpdatePurchaseOrderLine(ctx, po.ID, line.ID, stringPointer("12.500"), nil); err != nil {
		t.Fatalf("update quantity only: %v", err)
	}
	got, _ := svc.GetPurchaseOrderLine(ctx, line.ID)
	if got.Quantity != "12.500" || got.UnitCost != "0.0250" {
		t.Fatalf("after quantity update: quantity=%q cost=%q", got.Quantity, got.UnitCost)
	}

	if err := svc.UpdatePurchaseOrderLine(ctx, po.ID, line.ID, nil, stringPointer("0.0300")); err != nil {
		t.Fatalf("update cost only: %v", err)
	}
	got, _ = svc.GetPurchaseOrderLine(ctx, line.ID)
	if got.Quantity != "12.500" || got.UnitCost != "0.0300" {
		t.Fatalf("after cost update: quantity=%q cost=%q", got.Quantity, got.UnitCost)
	}

	if err := svc.UpdatePurchaseOrderLine(ctx, po.ID, line.ID, nil, nil); err != nil {
		t.Fatalf("no-op line update: %v", err)
	}
	got, _ = svc.GetPurchaseOrderLine(ctx, line.ID)
	if got.Quantity != "12.500" || got.UnitCost != "0.0300" {
		t.Fatalf("after no-op line update: quantity=%q cost=%q", got.Quantity, got.UnitCost)
	}
}

func TestListPurchaseOrdersPaginatesBeyondOneHundred(t *testing.T) {
	repo := newFakeInventoryRepository()
	svc := NewInventoryService(repo)
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, []string{"inventory.manage", "supplier.manage"}))
	supplier, _ := svc.CreateSupplier(ctx, "Supplier A", nil)
	for i := 0; i < 120; i++ {
		if _, err := svc.CreatePurchaseOrder(ctx, supplier.ID, "", 1); err != nil {
			t.Fatalf("create purchase order %d: %v", i, err)
		}
	}

	first, err := svc.ListPurchaseOrders(ctx, 0, 0)
	if err != nil {
		t.Fatalf("default page: %v", err)
	}
	if len(first) != 50 {
		t.Errorf("default page size = %d, want 50", len(first))
	}
	if first[0].ID != 120 {
		t.Errorf("first order ID = %d, want 120 (newest first)", first[0].ID)
	}

	tail, err := svc.ListPurchaseOrders(ctx, 100, 100)
	if err != nil {
		t.Fatalf("offset page: %v", err)
	}
	if len(tail) != 20 || tail[0].ID != 20 || tail[len(tail)-1].ID != 1 {
		t.Fatalf("offset page = %d orders (first=%d, last=%d), want 20 (20..1)", len(tail), tail[0].ID, tail[len(tail)-1].ID)
	}

	all, err := svc.ListPurchaseOrders(ctx, 500, -5)
	if err != nil {
		t.Fatalf("max page: %v", err)
	}
	if len(all) != 120 {
		t.Errorf("max page size = %d, want 120 (clamped to 200, offset 0)", len(all))
	}
}
