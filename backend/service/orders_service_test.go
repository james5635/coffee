package service

import (
	"context"
	"slices"
	"database/sql"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// fakeOrderRepository is an in-memory test double for repository.OrderRepository
// used by the order service tests. Only the surface used by AdvanceStatus and
// CompleteOrder behaves; everything else returns ErrNotFound or an empty set.
type fakeOrderRepository struct {
	mu                 sync.Mutex
	orders             map[int64]db.Order
	balances           map[int64]db.GetOrderPaymentBalanceRow
	customers          map[int64]db.Customer // keyed by user ID
	queue              []db.Order
	conflict           bool
	settings           db.ShopSetting
	products           map[int64]db.GetSellableProductRow
	promotions         map[string]db.Promotion
	promotionUses      map[int64]int32
	createdOrders      []db.CreateOrderParams
	nextOrderID        int64
	history            map[int64][]db.OrderStatusHistory
	items              map[int64][]db.OrderItem
	nextItemID         int64
	promotionUseExists bool
}

func newFakeOrderRepository() *fakeOrderRepository {
	return &fakeOrderRepository{
		orders:        map[int64]db.Order{},
		balances:      map[int64]db.GetOrderPaymentBalanceRow{},
		customers:     map[int64]db.Customer{},
		products:      map[int64]db.GetSellableProductRow{},
		promotions:    map[string]db.Promotion{},
		promotionUses: map[int64]int32{},
		history:       map[int64][]db.OrderStatusHistory{},
		items:         map[int64][]db.OrderItem{},
	}
}

func (f *fakeOrderRepository) WithinOrderTx(ctx context.Context, fn func(repository.OrderTx) error) error {
	return fn(&fakeOrderTx{repo: f})
}

type fakeOrderTx struct {
	repo *fakeOrderRepository
}

func (tx *fakeOrderTx) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	if tx.repo.settings.Name == "" {
		return db.ShopSetting{Name: "Test Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000", PaymentMethods: "cash,qr"}, nil
	}
	return tx.repo.settings, nil
}

func (tx *fakeOrderTx) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	customer, ok := tx.repo.customers[userID]
	if !ok {
		return db.Customer{}, repository.ErrNotFound
	}
	return customer, nil
}

func (tx *fakeOrderTx) GetOrCreateCustomer(ctx context.Context, userID int64) (db.Customer, error) {
	if customer, ok := tx.repo.customers[userID]; ok {
		return customer, nil
	}
	customer := db.Customer{ID: userID + 100, UserID: sql.NullInt64{Int64: userID, Valid: true}, DisplayName: "Customer"}
	tx.repo.customers[userID] = customer
	return customer, nil
}

func (tx *fakeOrderTx) GetSellableProduct(ctx context.Context, productID int64) (db.GetSellableProductRow, error) {
	if product, ok := tx.repo.products[productID]; ok {
		return product, nil
	}
	return db.GetSellableProductRow{}, repository.ErrNotFound
}

func (tx *fakeOrderTx) ListProductModifierGroups(ctx context.Context, productID int64) ([]db.ListProductModifierGroupsRow, error) {
	return nil, nil
}

func (tx *fakeOrderTx) CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
	tx.repo.nextOrderID++
	id := tx.repo.nextOrderID
	if id == 0 {
		id = 1
	}
	tx.repo.createdOrders = append(tx.repo.createdOrders, params)
	order := db.Order{
		ID: id, OrderNumber: sql.NullInt64{Int64: 1000 + id, Valid: true},
		CustomerID: params.CustomerID, CreatedBy: params.CreatedBy,
		Status: OrderPending, OrderType: params.OrderType,
		CustomerName: params.CustomerName, CustomerEmail: params.CustomerEmail,
		Notes: params.Notes, Subtotal: params.Subtotal,
		DiscountAmount: params.DiscountAmount, PromotionCode: params.PromotionCode,
		PromotionDiscount: params.PromotionDiscount, TaxAmount: params.TaxAmount,
		Total: params.Total, Currency: params.Currency, TaxRate: params.TaxRate,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	tx.repo.orders[id] = order
	return order, nil
}

func (tx *fakeOrderTx) AddOrderItem(ctx context.Context, params db.AddOrderItemParams) (db.OrderItem, error) {
	tx.repo.nextItemID++
	item := db.OrderItem{
		ID: tx.repo.nextItemID, OrderID: params.OrderID, ProductID: params.ProductID,
		ProductName: params.ProductName, Quantity: params.Quantity,
		UnitPrice: params.UnitPrice, LineTotal: params.LineTotal,
		SpecialInstructions: params.SpecialInstructions,
	}
	tx.repo.items[params.OrderID] = append(tx.repo.items[params.OrderID], item)
	return item, nil
}

func (tx *fakeOrderTx) AddOrderItemModifier(ctx context.Context, params db.AddOrderItemModifierParams) (db.OrderItemModifier, error) {
	return db.OrderItemModifier{}, nil
}

func (tx *fakeOrderTx) GetOrderForUpdate(ctx context.Context, orderID int64) (db.Order, error) {
	order, ok := tx.repo.orders[orderID]
	if !ok {
		return db.Order{}, repository.ErrNotFound
	}
	return order, nil
}

func (tx *fakeOrderTx) GetPaymentBalanceForUpdate(ctx context.Context, orderID int64) (db.GetOrderPaymentBalanceRow, error) {
	if row, ok := tx.repo.balances[orderID]; ok {
		return row, nil
	}
	return db.GetOrderPaymentBalanceRow{PaidTotal: "0.00", RefundedTotal: "0.00"}, nil
}

func (tx *fakeOrderTx) SetOrderStatus(ctx context.Context, orderID int64, expected, target string) (db.Order, error) {
	order, ok := tx.repo.orders[orderID]
	if !ok {
		return db.Order{}, repository.ErrNotFound
	}
	if tx.repo.conflict {
		return db.Order{}, repository.ErrConflict
	}
	order.Status = target
	order.UpdatedAt = time.Now()
	if target == OrderCompleted {
		order.CompletedAt = sqlNullTime(time.Now())
	}
	tx.repo.orders[orderID] = order
	return order, nil
}

func (tx *fakeOrderTx) ImportOrder(ctx context.Context, params db.ImportOrderParams) (db.Order, error) {
	return db.Order{}, nil
}

func (tx *fakeOrderTx) ImportPayment(ctx context.Context, params db.ImportPaymentParams) (db.Payment, error) {
	return db.Payment{}, nil
}

func (tx *fakeOrderTx) DeleteReportDemoPayments(ctx context.Context) error { return nil }

func (tx *fakeOrderTx) DeleteReportDemoOrders(ctx context.Context) error { return nil }

func (tx *fakeOrderTx) ListProductRecipes(ctx context.Context, productID int64) ([]db.ListProductRecipesRow, error) {
	return nil, nil
}

func (tx *fakeOrderTx) AddStockMovement(ctx context.Context, params db.AddStockMovementParams) (db.AddStockMovementRow, error) {
	return db.AddStockMovementRow{}, nil
}

func (tx *fakeOrderTx) GetItemByID(ctx context.Context, id int64) (db.InventoryItem, error) {
	return db.InventoryItem{}, repository.ErrNotFound
}

func (tx *fakeOrderTx) ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error) {
	return nil, nil
}

func (f *fakeOrderRepository) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	customer, ok := f.customers[userID]
	if !ok {
		return db.Customer{}, repository.ErrNotFound
	}
	return customer, nil
}

func (f *fakeOrderRepository) GetOrder(ctx context.Context, id int64) (db.Order, error) {
	order, ok := f.orders[id]
	if !ok {
		return db.Order{}, repository.ErrNotFound
	}
	return order, nil
}

func (f *fakeOrderRepository) ListOrderItems(ctx context.Context, orderID int64) ([]db.OrderItem, error) {
	return f.items[orderID], nil
}

func (f *fakeOrderRepository) ListOrderItemModifiers(ctx context.Context, orderItemID int64) ([]db.OrderItemModifier, error) {
	return nil, nil
}

func (f *fakeOrderRepository) ListOrderPayments(ctx context.Context, orderID int64) ([]db.Payment, error) {
	return nil, nil
}

func (f *fakeOrderRepository) listPreparation(extraStatuses ...string) ([]db.Order, error) {
	out := make([]db.Order, 0, len(f.queue))
	for _, row := range f.queue {
		if row.Status == "accepted" || row.Status == "preparing" || slices.Contains(extraStatuses, row.Status) {
			out = append(out, row)
		}
	}
	// Mirrors the SQL query: oldest accepted first (FIFO).
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (f *fakeOrderRepository) ListPreparationQueue(ctx context.Context) ([]db.Order, error) {
	return f.listPreparation()
}

func (f *fakeOrderRepository) ListPreparationAll(ctx context.Context) ([]db.Order, error) {
	return f.listPreparation("ready")
}

func (f *fakeOrderRepository) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	if f.settings.Name == "" {
		return db.ShopSetting{Name: "Test Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000", PaymentMethods: "cash,qr"}, nil
	}
	return f.settings, nil
}

func (f *fakeOrderRepository) EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error {
	return nil
}

func (f *fakeOrderRepository) ListProductsOrdered(ctx context.Context) ([]db.ListProductsOrderedRow, error) {
	return nil, nil
}

func sqlNullTime(t time.Time) sql.NullTime { return sql.NullTime{Time: t, Valid: true} }

func principal(userID int64, roles []string, permissions []string) utils.Principal {
	return utils.NewPrincipal(userID, roles, permissions)
}

func ctxWithPrincipal(principal utils.Principal) context.Context {
	return utils.WithPrincipal(context.Background(), principal)
}

func orderRow(id int64, status string, customerID sql.NullInt64, total string) db.Order {
	return db.Order{
		ID:          id,
		OrderNumber: sql.NullInt64{Int64: id, Valid: true},
		CustomerID:  customerID,
		Status:      status,
		OrderType:   "takeaway",
		Notes:       "",
		Subtotal:    total,
		TaxAmount:   "0.00",
		Total:       total,
		Currency:    "USD",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func balanceRow(paid, refunded string) db.GetOrderPaymentBalanceRow {
	return db.GetOrderPaymentBalanceRow{PaidTotal: paid, RefundedTotal: refunded}
}

func TestAdvanceStatusFollowsBRORD02TransitionTable(t *testing.T) {
	customerOwn := principal(9, []string{"customer"}, nil)
	customerOther := principal(10, []string{"customer"}, nil)
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status", "order.cancel"})
	barista := principal(2, []string{"barista"}, []string{"order.update_status"})
	admin := principal(3, []string{"admin"}, []string{"order.update_status", "order.cancel"})

	type transitionCase struct {
		name        string
		principal   utils.Principal
		from        string
		to          string
		customerID  sql.NullInt64 // order's customer; valid only for customer cases below
		ownCustomer bool          // principal's customer owns the order
		balancePaid string
		wantErr     error
	}

	cases := []transitionCase{
		{"cashier accepts paid PENDING", cashier, OrderPending, OrderAccepted, sql.NullInt64{}, false, "10.00", nil},
		{"barista cannot accept PENDING", barista, OrderPending, OrderAccepted, sql.NullInt64{}, false, "10.00", ErrForbidden},
		{"customer cannot accept PENDING", customerOwn, OrderPending, OrderAccepted, sql.NullInt64{}, false, "10.00", ErrForbidden},
		{"admin accepts paid PENDING", admin, OrderPending, OrderAccepted, sql.NullInt64{}, false, "10.00", nil},
		{"cashier cannot accept unpaid PENDING", cashier, OrderPending, OrderAccepted, sql.NullInt64{}, false, "0.00", ErrInsufficient},

		{"customer cancels own PENDING", customerOwn, OrderPending, OrderCancelled, sql.NullInt64{Int64: 5, Valid: true}, true, "0.00", nil},
		{"customer cannot cancel another customer's PENDING", customerOther, OrderPending, OrderCancelled, sql.NullInt64{Int64: 5, Valid: true}, false, "0.00", ErrForbidden},
		{"cashier cancels PENDING", cashier, OrderPending, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},
		{"barista cannot cancel PENDING", barista, OrderPending, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrForbidden},
		{"admin cancels PENDING", admin, OrderPending, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},

		{"admin starts preparing ACCEPTED", admin, OrderAccepted, OrderPreparing, sql.NullInt64{}, false, "0.00", nil},
		{"barista starts preparing ACCEPTED", barista, OrderAccepted, OrderPreparing, sql.NullInt64{}, false, "0.00", nil},
		{"cashier cannot start preparing ACCEPTED", cashier, OrderAccepted, OrderPreparing, sql.NullInt64{}, false, "0.00", ErrForbidden},
		{"cashier cancels ACCEPTED", cashier, OrderAccepted, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},
		{"admin cancels ACCEPTED", admin, OrderAccepted, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},
		{"barista cannot cancel ACCEPTED", barista, OrderAccepted, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrForbidden},

		{"barista marks ready PREPARING", barista, OrderPreparing, OrderReady, sql.NullInt64{}, false, "0.00", nil},
		{"admin marks ready PREPARING", admin, OrderPreparing, OrderReady, sql.NullInt64{}, false, "0.00", nil},
		{"cashier cannot mark ready PREPARING", cashier, OrderPreparing, OrderReady, sql.NullInt64{}, false, "0.00", ErrForbidden},
		{"admin cancels PREPARING", admin, OrderPreparing, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},
		{"cashier cannot cancel PREPARING", cashier, OrderPreparing, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrForbidden},
		{"barista cannot cancel PREPARING", barista, OrderPreparing, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrForbidden},

		{"cashier completes READY with zero balance", cashier, OrderReady, OrderCompleted, sql.NullInt64{}, false, "10.00", nil},
		{"admin completes READY with zero balance", admin, OrderReady, OrderCompleted, sql.NullInt64{}, false, "10.00", nil},
		{"barista cannot complete READY", barista, OrderReady, OrderCompleted, sql.NullInt64{}, false, "0.00", ErrForbidden},
		{"admin cancels READY", admin, OrderReady, OrderCancelled, sql.NullInt64{}, false, "0.00", nil},
		{"cashier cannot cancel READY", cashier, OrderReady, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrForbidden},

		{"PENDING to PREPARING is not in the table", cashier, OrderPending, OrderPreparing, sql.NullInt64{}, false, "0.00", ErrInvalidState},
		{"ACCEPTED to READY is not in the table", barista, OrderAccepted, OrderReady, sql.NullInt64{}, false, "0.00", ErrInvalidState},
		{"COMPLETED is terminal", admin, OrderCompleted, OrderCancelled, sql.NullInt64{}, false, "0.00", ErrInvalidState},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeOrderRepository()
			customerID := tc.customerID
			if !customerID.Valid {
				customerID = sql.NullInt64{}
			}
			repo.orders[1] = orderRow(1, tc.from, customerID, "10.00")
			if tc.ownCustomer {
				repo.customers[9] = db.Customer{
					ID:          5,
					UserID:      sql.NullInt64{Int64: 9, Valid: true},
					DisplayName: "Cara",
					Email:       sql.NullString{String: "cara@example.com", Valid: true},
				}
			}
			if tc.balancePaid != "0.00" {
				repo.balances[1] = balanceRow(tc.balancePaid, "0.00")
			}
			svc := NewOrderService(repo, nil)
			_, err := svc.AdvanceStatus(ctxWithPrincipal(tc.principal), 1, tc.to)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if repo.orders[1].Status != tc.to {
					t.Errorf("status = %q, want %q", repo.orders[1].Status, tc.to)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if repo.orders[1].Status != tc.from {
				t.Errorf("status = %q, want unchanged %q", repo.orders[1].Status, tc.from)
			}
		})
	}
}

func TestCompleteOrderRequiresZeroBalance(t *testing.T) {
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status"})

	// Outstanding balance: completion is rejected.
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderReady, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("3.00", "0.00")
	svc := NewOrderService(repo, nil)
	_, err := svc.CompleteOrder(ctxWithPrincipal(cashier), 1, nil)
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("error = %v, want %v", err, ErrInsufficient)
	}
	if repo.orders[1].Status != OrderReady {
		t.Errorf("status = %q, want unchanged %q", repo.orders[1].Status, OrderReady)
	}

	// Zero outstanding balance: completion succeeds.
	repo = newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderReady, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("10.00", "0.00")
	svc = NewOrderService(repo, nil)
	order, err := svc.CompleteOrder(ctxWithPrincipal(cashier), 1, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Status != OrderCompleted {
		t.Errorf("status = %q, want %q", order.Status, OrderCompleted)
	}
}

func TestCancelledOrderRequiresZeroNetPaid(t *testing.T) {
	cashier := principal(1, []string{"cashier"}, []string{"order.cancel"})

	// Net paid > 0: cancellation is rejected (BR-ORD-05).
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("10.00", "0.00")
	svc := NewOrderService(repo, nil)
	_, err := svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderCancelled)
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidState)
	}
	if repo.orders[1].Status != OrderPending {
		t.Errorf("status = %q, want unchanged %q", repo.orders[1].Status, OrderPending)
	}

	// Fully refunded: net paid is zero, cancellation is allowed.
	repo = newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("10.00", "10.00")
	svc = NewOrderService(repo, nil)
	_, err = svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderCancelled)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.orders[1].Status != OrderCancelled {
		t.Errorf("status = %q, want %q", repo.orders[1].Status, OrderCancelled)
	}
}

func TestAdvanceStatusRejectsStaleState(t *testing.T) {
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status"})
	repo := newFakeOrderRepository()
	repo.conflict = true
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("10.00", "0.00")
	svc := NewOrderService(repo, nil)
	_, err := svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderAccepted)
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidState)
	}
}

func TestPreparationQueueIsFIFOAndHidesContactData(t *testing.T) {
	now := time.Now()
	oldest := orderRow(1, OrderAccepted, sql.NullInt64{Int64: 5, Valid: true}, "10.00")
	oldest.CustomerEmail = sql.NullString{String: "cara@example.com", Valid: true}
	oldest.CreatedAt = now.Add(-2 * time.Minute)
	middle := orderRow(2, OrderPreparing, sql.NullInt64{Int64: 6, Valid: true}, "20.00")
	middle.CustomerEmail = sql.NullString{String: "bob@example.com", Valid: true}
	middle.CreatedAt = now.Add(-time.Minute)
	recent := orderRow(3, OrderAccepted, sql.NullInt64{Int64: 7, Valid: true}, "30.00")
	recent.CustomerEmail = sql.NullString{String: "alice@example.com", Valid: true}
	recent.CreatedAt = now

	repo := newFakeOrderRepository()
	repo.orders[1] = oldest
	repo.orders[2] = middle
	repo.orders[3] = recent
	repo.queue = []db.Order{recent, middle, oldest}
	svc := NewOrderService(repo, nil)

	// Barista-level principal: preparation queue permission only.
	barista := principal(2, []string{"barista"}, []string{"order.read.preparation_queue"})
	orders, err := svc.PreparationQueue(ctxWithPrincipal(barista), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(orders) != 3 {
		t.Fatalf("got %d orders, want 3", len(orders))
	}
	// BR-PREP-01: oldest accepted first (FIFO).
	if orders[0].ID != 1 || orders[1].ID != 2 || orders[2].ID != 3 {
		t.Errorf("order ids = %v, want [1 2 3]", ordersIDs(orders))
	}
	// BR-PREP-02: contact data hidden for queue readers.
	for _, order := range orders {
		if order.CustomerEmail.Valid {
			t.Errorf("customer email = %q, want null", order.CustomerEmail.String)
		}
		if len(order.Payments) != 0 {
			t.Errorf("payments = %d, want 0", len(order.Payments))
		}
	}

	// Staff with full order reads see contact data unchanged.
	admin := principal(3, []string{"admin"}, []string{"order.read.all", "order.read.preparation_queue"})
	orders, err = svc.PreparationQueue(ctxWithPrincipal(admin), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if orders[0].CustomerEmail.String != "cara@example.com" {
		t.Errorf("customer email = %q, want cara@example.com", orders[0].CustomerEmail.String)
	}
}

// Covers BR-PREP-01: the "all" preparation view includes ready orders while
// the default queue excludes them, with the same preparation permission.
func TestPreparationQueueIncludeReady(t *testing.T) {
	repo := newFakeOrderRepository()
	accepted := orderRow(1, "accepted", sql.NullInt64{}, "5.00")
	ready := orderRow(2, "ready", sql.NullInt64{}, "5.00")
	repo.orders[accepted.ID] = accepted
	repo.orders[ready.ID] = ready
	repo.queue = []db.Order{ready, accepted}
	svc := NewOrderService(repo, nil)
	barista := principal(2, []string{"barista"}, []string{"order.read.preparation_queue"})

	queue, err := svc.PreparationQueue(ctxWithPrincipal(barista), false)
	if err != nil || len(queue) != 1 || queue[0].ID != 1 {
		t.Fatalf("queue = %+v err=%v, want only accepted order", queue, err)
	}
	all, err := svc.PreparationQueue(ctxWithPrincipal(barista), true)
	if err != nil || len(all) != 2 {
		t.Fatalf("all = %+v err=%v, want accepted and ready orders", all, err)
	}
	if _, err := svc.PreparationQueue(context.Background(), true); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anonymous includeReady: got %v, want ErrUnauthenticated", err)
	}
}

func ordersIDs(orders []OrderView) []int64 {
	ids := make([]int64, 0, len(orders))
	for _, order := range orders {
		ids = append(ids, order.ID)
	}
	return ids
}

func (tx *fakeOrderTx) GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error) {
	if promotion, ok := tx.repo.promotions[code]; ok {
		return promotion, nil
	}
	return db.Promotion{}, repository.ErrNotFound
}

func (tx *fakeOrderTx) CountPromotionUses(ctx context.Context, promotionID int64) (int32, error) {
	return tx.repo.promotionUses[promotionID], nil
}

func (tx *fakeOrderTx) CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error) {
	return 0, nil
}

func (tx *fakeOrderTx) CreatePromotionUse(ctx context.Context, params db.CreatePromotionUseParams) (db.PromotionUse, error) {
	tx.repo.promotionUses[params.PromotionID]++
	return db.PromotionUse{ID: 1, PromotionID: params.PromotionID, OrderID: params.OrderID}, nil
}

func (tx *fakeOrderTx) CreateOrderStatusHistory(ctx context.Context, params db.CreateOrderStatusHistoryParams) (db.OrderStatusHistory, error) {
	entry := db.OrderStatusHistory{
		ID: int64(len(tx.repo.history[params.OrderID]) + 1), OrderID: params.OrderID,
		FromStatus: params.FromStatus, ToStatus: params.ToStatus,
		ActorID: params.ActorID, Reason: params.Reason, CreatedAt: time.Now(),
	}
	tx.repo.history[params.OrderID] = append(tx.repo.history[params.OrderID], entry)
	return entry, nil
}

func (tx *fakeOrderTx) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return db.AuditLog{}, nil
}

func (tx *fakeOrderTx) GetCustomerByID(ctx context.Context, id int64) (db.Customer, error) {
	return db.Customer{}, repository.ErrNotFound
}

func (f *fakeOrderRepository) GetUserByID(ctx context.Context, userID int64) (db.User, error) {
	return db.User{ID: userID, DisplayName: "Cashier"}, nil
}

func (f *fakeOrderRepository) ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]db.Order, error) {
	rows := make([]db.Order, 0, len(f.orders))
	for _, order := range f.orders {
		if status != "" && order.Status != status {
			continue
		}
		rows = append(rows, order)
	}
	return rows, nil
}

func (f *fakeOrderRepository) ListCustomerOrders(ctx context.Context, customerID int64, pageSize, pageOffset int32) ([]db.Order, error) {
	rows := make([]db.Order, 0, len(f.orders))
	for _, order := range f.orders {
		if order.CustomerID.Valid && order.CustomerID.Int64 == customerID {
			rows = append(rows, order)
		}
	}
	return rows, nil
}

func (f *fakeOrderRepository) ListOrderStatusHistory(ctx context.Context, orderID int64) ([]db.OrderStatusHistory, error) {
	return f.history[orderID], nil
}

func (tx *fakeOrderTx) UpdatePendingOrderTotals(ctx context.Context, params db.UpdatePendingOrderTotalsParams) (db.Order, error) {
	return db.Order{}, nil
}

func (tx *fakeOrderTx) PromotionUseExistsForOrder(ctx context.Context, orderID int64) (bool, error) {
	return tx.repo.promotionUseExists, nil
}

func placeOrderInput() PlaceOrderInput {
	return PlaceOrderInput{
		OrderType: OrderTakeaway,
		Items:     []PlaceOrderItemInput{{ProductID: 1, Quantity: 1}},
	}
}

func TestPlaceOrderRequiresAuthentication(t *testing.T) {
	repo := newFakeOrderRepository()
	svc := NewOrderService(repo, nil)
	if _, err := svc.PlaceOrder(context.Background(), placeOrderInput()); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestPlaceOrderCustomerCannotUseWalkInOrAnotherCustomer(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = db.GetSellableProductRow{ID: 1, Name: "Espresso", Price: "2.00"}
	svc := NewOrderService(repo, nil)
	customer := principal(9, []string{"customer"}, []string{"order.create"})
	ctx := ctxWithPrincipal(customer)

	walkIn := placeOrderInput()
	walkIn.OrderType = OrderWalkIn
	if _, err := svc.PlaceOrder(ctx, walkIn); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("walk-in: expected ErrInvalidInput, got %v", err)
	}

	otherCustomer := placeOrderInput()
	otherCustomer.CustomerID = int64Pointer(42)
	if _, err := svc.PlaceOrder(ctx, otherCustomer); !errors.Is(err, ErrForbidden) {
		t.Errorf("other customer: expected ErrForbidden, got %v", err)
	}
}

func TestPlaceOrderPromotionRequiresApplyPermission(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = db.GetSellableProductRow{ID: 1, Name: "Espresso", Price: "2.00"}
	repo.promotions["TEN"] = db.Promotion{ID: 5, Code: "TEN", Type: "percentage", Value: "10.00", IsActive: true, StartsAt: time.Now().Add(-time.Hour)}
	svc := NewOrderService(repo, nil)
	customer := principal(9, []string{"customer"}, []string{"order.create"})
	input := placeOrderInput()
	input.PromotionCode = "TEN"
	if _, err := svc.PlaceOrder(ctxWithPrincipal(customer), input); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestPlaceOrderComputesTaxAndSnapshotsRate(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.10000", PaymentMethods: "cash,qr"}
	repo.products[1] = db.GetSellableProductRow{ID: 1, Name: "Espresso", Price: "10.00"}
	svc := NewOrderService(repo, nil)
	cashier := principal(1, []string{"cashier"}, []string{"order.create"})

	order, err := svc.PlaceOrder(ctxWithPrincipal(cashier), placeOrderInput())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if order.Subtotal != "10.00" || order.TaxAmount != "1.00" || order.Total != "11.00" {
		t.Errorf("subtotal/tax/total = %s/%s/%s, want 10.00/1.00/11.00", order.Subtotal, order.TaxAmount, order.Total)
	}
	if order.TaxRate != "0.10000" {
		t.Errorf("tax rate snapshot = %q, want 0.10000", order.TaxRate)
	}
	if order.Currency != "USD" {
		t.Errorf("currency snapshot = %q, want USD", order.Currency)
	}
}

func TestPlaceOrderAppliesPromotionToDiscountedSubtotal(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.10000", PaymentMethods: "cash,qr"}
	repo.products[1] = db.GetSellableProductRow{ID: 1, Name: "Espresso", Price: "10.00"}
	repo.promotions["TEN"] = db.Promotion{ID: 5, Code: "TEN", Type: "percentage", Value: "10.00", IsActive: true, StartsAt: time.Now().Add(-time.Hour)}
	svc := NewOrderService(repo, nil)
	cashier := principal(1, []string{"cashier"}, []string{"order.create", "promotion.apply"})
	input := placeOrderInput()
	input.PromotionCode = "TEN"

	order, err := svc.PlaceOrder(ctxWithPrincipal(cashier), input)
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	// 10.00 - 1.00 discount = 9.00; 10% tax = 0.90; total 9.90.
	if order.DiscountAmount != "1.00" || order.TaxAmount != "0.90" || order.Total != "9.90" {
		t.Errorf("discount/tax/total = %s/%s/%s, want 1.00/0.90/9.90", order.DiscountAmount, order.TaxAmount, order.Total)
	}
	if order.PromotionCode.String != "TEN" || !order.PromotionCode.Valid {
		t.Errorf("promotion snapshot = %+v, want TEN", order.PromotionCode)
	}
	if repo.promotionUses[5] != 1 {
		t.Errorf("promotion uses = %d, want 1", repo.promotionUses[5])
	}
}

// Covers BR-PAY-11: full payment is required before an order can be accepted
// into the preparation queue.
func TestAcceptRequiresFullPaymentBeforePreparation(t *testing.T) {
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status"})

	for _, paid := range []string{"0.00", "4.00"} {
		repo := newFakeOrderRepository()
		repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
		repo.balances[1] = balanceRow(paid, "0.00")
		svc := NewOrderService(repo, nil)
		_, err := svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderAccepted)
		if !errors.Is(err, ErrInsufficient) {
			t.Fatalf("paid=%s: got %v, want ErrInsufficient", paid, err)
		}
		if len(repo.history[1]) != 0 {
			t.Fatalf("paid=%s: status history should not be written, got %+v", paid, repo.history[1])
		}
	}

	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "10.00")
	repo.balances[1] = balanceRow("10.00", "0.00")
	svc := NewOrderService(repo, nil)
	order, err := svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderAccepted)
	if err != nil {
		t.Fatalf("fully paid accept: %v", err)
	}
	if order.Status != OrderAccepted {
		t.Fatalf("status = %s, want ACCEPTED", order.Status)
	}
}

func TestAdvanceStatusRecordsHistory(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderPending, sql.NullInt64{}, "5.00")
	repo.balances[1] = balanceRow("5.00", "0.00")
	svc := NewOrderService(repo, nil)
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status"})

	if _, err := svc.AdvanceStatus(ctxWithPrincipal(cashier), 1, OrderAccepted); err != nil {
		t.Fatalf("AdvanceStatus: %v", err)
	}
	history := repo.history[1]
	if len(history) != 1 {
		t.Fatalf("history = %+v, want one entry", history)
	}
	if history[0].FromStatus.String != OrderPending || history[0].ToStatus != OrderAccepted {
		t.Errorf("entry = %+v, want pending -> accepted", history[0])
	}
	if !history[0].ActorID.Valid || history[0].ActorID.Int64 != 1 {
		t.Errorf("actor = %+v, want user 1", history[0].ActorID)
	}
}

func TestForcedCompletionRequiresAdminAndReason(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.orders[1] = orderRow(1, OrderReady, sql.NullInt64{}, "5.00")
	svc := NewOrderService(repo, nil)
	cashier := principal(1, []string{"cashier"}, []string{"order.update_status"})
	admin := principal(2, []string{"admin"}, []string{"order.update_status"})
	reason := "customer left"

	if _, err := svc.CompleteOrder(ctxWithPrincipal(cashier), 1, &reason); !errors.Is(err, ErrInsufficient) {
		t.Errorf("cashier: expected ErrInsufficient, got %v", err)
	}
	if _, err := svc.CompleteOrder(ctxWithPrincipal(admin), 1, nil); !errors.Is(err, ErrInsufficient) {
		t.Errorf("admin without reason: expected ErrInsufficient, got %v", err)
	}
	if _, err := svc.CompleteOrder(ctxWithPrincipal(admin), 1, &reason); err != nil {
		t.Errorf("admin with reason: unexpected error %v", err)
	}
}

func TestReceiptAssemblesShopIdentityAndCashier(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.settings = db.ShopSetting{
		ID: 1, Name: "Koffchak", Currency: "USD", Timezone: "UTC",
		TaxRate: "0.00000", ReceiptFooter: "Thanks!",
	}
	repo.orders[1] = orderRow(1, OrderReady, sql.NullInt64{}, "5.00")

	svc := NewOrderService(repo, nil)
	admin := principal(3, []string{"admin"}, []string{"order.read.all"})
	receipt, err := svc.Receipt(ctxWithPrincipal(admin), 1)
	if err != nil {
		t.Fatalf("Receipt: %v", err)
	}
	if receipt.Shop.Name != "Koffchak" || receipt.Shop.ReceiptFooter != "Thanks!" {
		t.Errorf("shop = %+v, want the configured identity", receipt.Shop)
	}
	if receipt.Order.ID != 1 {
		t.Errorf("order = %d, want 1", receipt.Order.ID)
	}
}

// Covers BR-ORD-06: order numbers are unique and assigned by the server.
func TestOrderNumbersAreServerAssignedAndUnique(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = sellableProduct("1.00")
	svc := NewOrderService(repo, nil)
	ctx := staffPrincipal()
	first, err := svc.PlaceOrder(ctx, placeOrderInput())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	second, err := svc.PlaceOrder(ctx, placeOrderInput())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if !first.OrderNumber.Valid || !second.OrderNumber.Valid || first.OrderNumber.Int64 == second.OrderNumber.Int64 {
		t.Errorf("order numbers = %v / %v, want unique server-assigned values", first.OrderNumber, second.OrderNumber)
	}
}

// Covers BR-ORD-07: line items snapshot catalog values at creation.
func TestOrderItemsSnapshotCatalogValues(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = sellableProduct("5.00")
	svc := NewOrderService(repo, nil)
	created, err := svc.PlaceOrder(staffPrincipal(), placeOrderInput())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if len(created.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(created.Items))
	}
	item := created.Items[0]
	if item.ProductName != "Espresso" || item.UnitPrice != "5.00" || item.LineTotal != "5.00" {
		t.Errorf("item snapshot = %+v", item)
	}
}

// Covers BR-ORD-08: an order needs at least one item and quantities are >= 1.
func TestOrdersRejectEmptyOrZeroQuantityItems(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.products[1] = sellableProduct("5.00")
	svc := NewOrderService(repo, nil)
	if _, err := svc.PlaceOrder(staffPrincipal(), PlaceOrderInput{OrderType: OrderTakeaway}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("zero items: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.PlaceOrder(staffPrincipal(), PlaceOrderInput{
		OrderType: OrderTakeaway,
		Items:     []PlaceOrderItemInput{{ProductID: 1, Quantity: 0}},
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("zero quantity: expected ErrInvalidInput, got %v", err)
	}
}

// Covers BR-PREP-05: a customer can track only their own order.
func TestCustomersCanOnlyTrackTheirOwnOrders(t *testing.T) {
	repo := newFakeOrderRepository()
	repo.customers[7] = db.Customer{ID: 70, UserID: sqlNullInt64(7), DisplayName: "Alice"}
	repo.orders[1] = orderRow(1, OrderPending, sqlNullInt64(70), "5.00")
	repo.orders[2] = orderRow(2, OrderPending, sqlNullInt64(71), "5.00")
	svc := NewOrderService(repo, nil)
	customer := ctxWithPrincipal(principal(7, []string{"customer"}, []string{"order.read.own"}))
	if _, err := svc.GetOrder(customer, 1); err != nil {
		t.Errorf("own order: %v", err)
	}
	if _, err := svc.GetOrder(customer, 2); !errors.Is(err, ErrForbidden) {
		t.Errorf("other customer order: expected ErrForbidden, got %v", err)
	}
}
