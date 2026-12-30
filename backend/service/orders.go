package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

type orderService struct {
	repository repository.OrderRepository
	inventory  InventoryService
}

func NewOrderService(repo repository.OrderRepository, inventory InventoryService) OrderService {
	return &orderService{repository: repo, inventory: inventory}
}

type pricedLine struct {
	product   db.GetSellableProductRow
	quantity  int32
	lineTotal Money
	modifiers []db.OrderItemModifier
	note      string
}

func (s *orderService) PlaceOrder(ctx context.Context, input PlaceOrderInput) (OrderView, error) {
	if len(input.Items) == 0 {
		return OrderView{}, fmt.Errorf("%w: order must contain at least one item", ErrInvalidInput)
	}
	if !validOrderType(input.OrderType) {
		return OrderView{}, fmt.Errorf("%w: unsupported order type", ErrInvalidInput)
	}
	// BR-ACC-04: only the public catalog is anonymous; ordering requires an
	// authenticated principal.
	principal, err := principalFor(ctx)
	if err != nil {
		return OrderView{}, err
	}
	if err := requirePermission(principal, "order.create"); err != nil {
		return OrderView{}, err
	}
	customerOnly := principal.HasRole(OrderCustomer) && !isStaff(principal)
	if customerOnly && input.OrderType == OrderWalkIn {
		return OrderView{}, fmt.Errorf("%w: walk-in orders are staff only", ErrInvalidInput)
	}
	if customerOnly && input.CustomerID != nil {
		return OrderView{}, fmt.Errorf("%w: customers order for themselves", ErrForbidden)
	}

	var created OrderView
	err = s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		settings, err := tx.GetShopSettings(ctx)
		if err != nil {
			return fmt.Errorf("get shop settings: %w", err)
		}
		taxRate, err := utils.ParseTaxRate(settings.TaxRate)
		if err != nil {
			return err
		}
		// The customer is always resolved from the authenticated identity for
		// customers; staff may attach any customer or keep the order walk-in
		// (BR-ACC-03, FR-POS-01).
		var customer *db.Customer
		if customerOnly {
			resolved, err := tx.GetOrCreateCustomer(ctx, principal.UserID)
			if err != nil {
				return fmt.Errorf("resolve customer: %w", err)
			}
			customer = &resolved
		} else if input.CustomerID != nil {
			resolved, err := tx.GetCustomerByID(ctx, *input.CustomerID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return fmt.Errorf("%w: unknown customer", ErrInvalidInput)
				}
				return fmt.Errorf("resolve customer: %w", err)
			}
			customer = &resolved
		}

		lines := make([]pricedLine, 0, len(input.Items))
		var subtotal Money
		for _, lineInput := range input.Items {
			if lineInput.Quantity <= 0 {
				return fmt.Errorf("%w: item quantity must be positive", ErrInvalidInput)
			}
			product, err := tx.GetSellableProduct(ctx, lineInput.ProductID)
			if errors.Is(err, repository.ErrNotFound) {
				return fmt.Errorf("%w: product %d is unavailable", ErrInvalidInput, lineInput.ProductID)
			}
			if err != nil {
				return fmt.Errorf("load product: %w", err)
			}
			groupRows, err := tx.ListProductModifierGroups(ctx, product.ID)
			if err != nil {
				return fmt.Errorf("load product modifiers: %w", err)
			}
			modifiers, modifierTotal, err := priceModifiers(modifierGroupsFromRows(groupRows), lineInput.ModifierIDs)
			if err != nil {
				return err
			}
			unitPrice, err := utils.ParseMoney(product.Price)
			if err != nil {
				return err
			}
			unitTotal, err := addMoney(unitPrice, modifierTotal)
			if err != nil || unitTotal < 0 {
				return fmt.Errorf("%w: item price is out of range", ErrInvalidInput)
			}
			lineTotal, err := multiplyMoney(unitTotal, lineInput.Quantity)
			if err != nil {
				return err
			}
			subtotal, err = addMoney(subtotal, lineTotal)
			if err != nil {
				return err
			}
			lines = append(lines, pricedLine{
				product: product, quantity: lineInput.Quantity, lineTotal: lineTotal,
				modifiers: modifiers, note: strings.TrimSpace(lineInput.SpecialInstructions),
			})
		}

		// Promotion is validated inside the transaction so usage limits cannot
		// be exceeded by concurrent orders (BR-PROMO-01..05).
		var promotion db.Promotion
		var discount Money
		code := strings.TrimSpace(input.PromotionCode)
		if code != "" {
			if err := requirePermission(principal, "promotion.apply"); err != nil {
				return err
			}
			var customerID *int64
			if customer != nil {
				customerID = &customer.ID
			}
			promotion, discount, err = pricePromotion(ctx, tx, code, subtotal, customerID)
			if err != nil {
				return err
			}
		}
		discounted, err := addMoney(subtotal, -discount)
		if err != nil || discounted < 0 {
			return fmt.Errorf("%w: discount exceeds subtotal", ErrInvalidInput)
		}
		// BR-PRICE-02: tax is computed on the discounted subtotal.
		tax, err := calculateTax(discounted, taxRate)
		if err != nil {
			return err
		}
		total, err := addMoney(discounted, tax)
		if err != nil {
			return err
		}
		params := db.CreateOrderParams{
			OrderType: input.OrderType, Notes: strings.TrimSpace(input.Notes),
			Subtotal: utils.FormatMoney(subtotal), DiscountAmount: utils.FormatMoney(discount),
			PromotionDiscount: utils.FormatMoney(discount),
			TaxAmount:         utils.FormatMoney(tax),
			Total:             utils.FormatMoney(total), Currency: settings.Currency,
			TaxRate: utils.FormatTaxRate(taxRate),
		}
		if code != "" {
			params.PromotionCode = sql.NullString{String: code, Valid: true}
		}
		if customer != nil {
			params.CustomerID = nullInt64(&customer.ID)
			params.CustomerName = nullString(&customer.DisplayName)
			params.CustomerEmail = customer.Email
		} else {
			params.CustomerName = nullString(cleanedString(input.CustomerName))
			params.CustomerEmail = nullString(cleanedString(input.CustomerEmail))
		}
		params.CreatedBy = nullInt64(&principal.UserID)
		order, err := tx.CreateOrder(ctx, params)
		if err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		if promotion.ID != 0 {
			var promotionCustomerID sql.NullInt64
			if customer != nil {
				promotionCustomerID = nullInt64(&customer.ID)
			}
			if _, err := tx.CreatePromotionUse(ctx, db.CreatePromotionUseParams{
				PromotionID: promotion.ID, OrderID: order.ID, CustomerID: promotionCustomerID,
			}); err != nil {
				return fmt.Errorf("record promotion use: %w", err)
			}
		}
		// BR-ORD-09: the creation is the first recorded state change.
		entry, err := tx.CreateOrderStatusHistory(ctx, db.CreateOrderStatusHistoryParams{
			OrderID: order.ID, ToStatus: OrderPending,
			ActorID: nullInt64(&principal.UserID),
		})
		if err != nil {
			return fmt.Errorf("record order status history: %w", err)
		}
		created = OrderView{
			Order: order, Items: make([]OrderItemView, 0, len(lines)),
			Payments: make([]db.Payment, 0), History: []db.OrderStatusHistory{entry},
		}
		for _, line := range lines {
			item, err := tx.AddOrderItem(ctx, db.AddOrderItemParams{
				OrderID: order.ID, ProductID: nullInt64(&line.product.ID),
				ProductName: line.product.Name, Quantity: line.quantity,
				UnitPrice: line.product.Price, LineTotal: utils.FormatMoney(line.lineTotal),
				SpecialInstructions: line.note,
			})
			if err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
			itemView := OrderItemView{OrderItem: item, Modifiers: make([]db.OrderItemModifier, 0, len(line.modifiers))}
			for _, modifier := range line.modifiers {
				modifier.OrderItemID = item.ID
				saved, err := tx.AddOrderItemModifier(ctx, db.AddOrderItemModifierParams{
					OrderItemID: modifier.OrderItemID, ModifierID: modifier.ModifierID,
					ModifierName: modifier.ModifierName, PriceDelta: modifier.PriceDelta,
				})
				if err != nil {
					return fmt.Errorf("create order item modifier: %w", err)
				}
				itemView.Modifiers = append(itemView.Modifiers, saved)
			}
			created.Items = append(created.Items, itemView)
		}
		return nil
	})
	if err != nil {
		return OrderView{}, err
	}
	return created, nil
}

func (s *orderService) GetOrder(ctx context.Context, id int64) (OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return OrderView{}, err
	}
	order, err := s.loadOrder(ctx, id)
	if err != nil {
		return OrderView{}, serviceRepositoryError(err)
	}
	if principal.HasPermission("order.read.all") {
		return redactPreparationOrder(principal, order), nil
	}
	if principal.HasPermission("order.read.assigned") && order.CreatedBy.Valid && order.CreatedBy.Int64 == principal.UserID {
		return redactPreparationOrder(principal, order), nil
	}
	if principal.HasPermission("order.read.own") {
		customer, err := s.repository.GetCustomerByUserID(ctx, principal.UserID)
		if err == nil && order.CustomerID.Valid && order.CustomerID.Int64 == customer.ID {
			return redactPreparationOrder(principal, order), nil
		}
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return OrderView{}, err
		}
	}
	return OrderView{}, ErrForbidden
}

// ListOrders returns staff order listings filtered by status.
func (s *orderService) ListOrders(ctx context.Context, status string, pageSize, pageOffset int32) ([]OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if !principal.HasPermission("order.read.all") && !principal.HasPermission("order.read.assigned") {
		return nil, ErrForbidden
	}
	if status != "" && !validOrderStatus(status) {
		return nil, fmt.Errorf("%w: unknown order status", ErrInvalidInput)
	}
	pageSize, pageOffset = clampPage(pageSize, pageOffset)
	rows, err := s.repository.ListOrders(ctx, status, pageSize, pageOffset)
	if err != nil {
		return nil, err
	}
	return s.assembleOrders(ctx, principal, rows)
}

// MyOrders returns the authenticated customer's own orders (BR-ACC-03).
func (s *orderService) MyOrders(ctx context.Context, pageSize, pageOffset int32) ([]OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if !principal.HasRole(OrderCustomer) || isStaff(principal) {
		return nil, ErrForbidden
	}
	customer, err := s.repository.GetCustomerByUserID(ctx, principal.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return []OrderView{}, nil
		}
		return nil, err
	}
	pageSize, pageOffset = clampPage(pageSize, pageOffset)
	rows, err := s.repository.ListCustomerOrders(ctx, customer.ID, pageSize, pageOffset)
	if err != nil {
		return nil, err
	}
	return s.assembleOrders(ctx, principal, rows)
}

func (s *orderService) assembleOrders(ctx context.Context, principal utils.Principal, rows []db.Order) ([]OrderView, error) {
	orders := make([]OrderView, 0, len(rows))
	for _, row := range rows {
		order, err := s.loadOrder(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		orders = append(orders, redactPreparationOrder(principal, order))
	}
	return orders, nil
}

func (s *orderService) PreparationQueue(ctx context.Context, includeReady bool) ([]OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "order.read.preparation_queue"); err != nil {
		return nil, err
	}
	var rows []db.Order
	if includeReady {
		rows, err = s.repository.ListPreparationAll(ctx)
	} else {
		rows, err = s.repository.ListPreparationQueue(ctx)
	}
	if err != nil {
		return nil, err
	}
	return s.assembleOrders(ctx, principal, rows)
}

// orderTransition is one allowed row of the BR-ORD-02 transition table with the
// guard that decides which actors may perform it. Any (from, to) pair not
// listed here is rejected with INVALID_STATE.
type orderTransition struct {
	from, to string
	guard    func(utils.Principal) error
}

// orderTransitions is the complete BR-ORD-02 transition table.
var orderTransitions = []orderTransition{
	{OrderPending, OrderAccepted, staffGuard("order.update_status", OrderCashier, OrderAdmin)},
	{OrderPending, OrderCancelled, customerCancelOrStaffCancel},
	{OrderAccepted, OrderPreparing, staffGuard("order.update_status", OrderBarista, OrderAdmin)},
	{OrderAccepted, OrderCancelled, staffGuard("order.cancel", OrderCashier, OrderAdmin)},
	{OrderPreparing, OrderReady, staffGuard("order.update_status", OrderBarista, OrderAdmin)},
	{OrderPreparing, OrderCancelled, staffGuard("order.cancel", OrderAdmin)},
	{OrderReady, OrderCompleted, staffGuard("order.update_status", OrderCashier, OrderAdmin)},
	{OrderReady, OrderCancelled, staffGuard("order.cancel", OrderAdmin)},
}

// staffGuard requires the given permission and one of the allowed roles.
func staffGuard(permission string, roles ...string) func(utils.Principal) error {
	return func(principal utils.Principal) error {
		if err := requirePermission(principal, permission); err != nil {
			return err
		}
		for _, role := range roles {
			if principal.HasRole(role) {
				return nil
			}
		}
		return ErrForbidden
	}
}

// customerCancelOrStaffCancel allows a customer to cancel only their own
// order (ownership and the PENDING pre-condition are checked by the caller;
// the transition table already limits this row to PENDING -> CANCELLED).
// Cashiers and admins need the order.cancel permission.
func customerCancelOrStaffCancel(principal utils.Principal) error {
	if principal.HasRole("customer") && !isStaff(principal) {
		return nil
	}
	return staffGuard("order.cancel", OrderCashier, OrderAdmin)(principal)
}

const (
	OrderAdmin    = "admin"
	OrderCashier  = "cashier"
	OrderBarista  = "barista"
	OrderCustomer = "customer"
)

func findTransition(from, target string) (orderTransition, bool) {
	for _, rule := range orderTransitions {
		if rule.from == from && rule.to == target {
			return rule, true
		}
	}
	return orderTransition{}, false
}

func paymentOutstanding(ctx context.Context, tx repository.OrderTx, orderID int64) (Money, error) {
	balance, err := tx.GetPaymentBalanceForUpdate(ctx, orderID)
	if err != nil {
		return 0, err
	}
	paid, err := utils.ParseMoney(balance.PaidTotal)
	if err != nil {
		return 0, err
	}
	refunded, err := utils.ParseMoney(balance.RefundedTotal)
	if err != nil {
		return 0, err
	}
	return paid - refunded, nil
}

// orderRemainingBalance is the portion of the order total not yet covered by
// successful payments minus refunds (BR-PAY-03).
func orderRemainingBalance(ctx context.Context, tx repository.OrderTx, order db.Order) (Money, error) {
	outstanding, err := paymentOutstanding(ctx, tx, order.ID)
	if err != nil {
		return 0, err
	}
	total, err := utils.ParseMoney(order.Total)
	if err != nil {
		return 0, err
	}
	return total - outstanding, nil
}

// netPaidZero reports whether the order's net paid amount is zero after
// refunds (BR-ORD-05).
func netPaidZero(ctx context.Context, tx repository.OrderTx, orderID int64) (bool, error) {
	outstanding, err := paymentOutstanding(ctx, tx, orderID)
	if err != nil {
		return false, err
	}
	return outstanding == 0, nil
}

func (s *orderService) AdvanceStatus(ctx context.Context, id int64, target string) (OrderView, error) {
	return s.advance(ctx, id, target, "")
}

// CompleteOrder completes a READY order. An admin may force completion of an
// unpaid order with a recorded reason, which is audited (BR-ORD-04).
func (s *orderService) CompleteOrder(ctx context.Context, id int64, forceReason *string) (OrderView, error) {
	reason := ""
	if forceReason != nil {
		reason = strings.TrimSpace(*forceReason)
	}
	return s.advance(ctx, id, OrderCompleted, reason)
}

func (s *orderService) advance(ctx context.Context, id int64, target, forceReason string) (OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return OrderView{}, err
	}
	var updated db.Order
	err = s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		current, err := tx.GetOrderForUpdate(ctx, id)
		if err != nil {
			return serviceRepositoryError(err)
		}
		rule, ok := findTransition(current.Status, target)
		if !ok {
			return ErrInvalidState
		}
		if err := rule.guard(principal); err != nil {
			return err
		}
		// BR-ORD-03: a customer can cancel only their own order.
		if target == OrderCancelled && principal.HasRole("customer") && !isStaff(principal) {
			customer, err := tx.GetCustomerByUserID(ctx, principal.UserID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return ErrForbidden
				}
				return err
			}
			if !current.CustomerID.Valid || current.CustomerID.Int64 != customer.ID {
				return ErrForbidden
			}
		}
		// BR-ORD-05: an order that has received any payment cannot be
		// cancelled unless its net paid amount is zero after refunds.
		if target == OrderCancelled {
			zero, err := netPaidZero(ctx, tx, id)
			if err != nil {
				return err
			}
			if !zero {
				return ErrInvalidState
			}
		}
		// BR-PAY-11: pay up front — an order must be fully paid before it can
		// be accepted into the preparation queue.
		if target == OrderAccepted {
			remaining, err := orderRemainingBalance(ctx, tx, current)
			if err != nil {
				return err
			}
			if remaining > 0 {
				return ErrInsufficient
			}
		}
		forced := false
		// BR-ORD-04: an order can be completed only when its outstanding
		// balance is zero; an admin may force it with a recorded reason.
		if target == OrderCompleted {
			remaining, err := orderRemainingBalance(ctx, tx, current)
			if err != nil {
				return err
			}
			if remaining > 0 {
				if !principal.HasRole(OrderAdmin) || forceReason == "" {
					return ErrInsufficient
				}
				forced = true
			}
			// BR-INV-03: consume recipe stock in the same transaction as
			// completion; rejected if any ingredient is insufficient.
			if s.inventory != nil {
				items, err := tx.ListOrderItems(ctx, id)
				if err != nil {
					return err
				}
				orderNumber := ""
				if current.OrderNumber.Valid {
					orderNumber = fmt.Sprintf("%d", current.OrderNumber.Int64)
				}
				if err := s.inventory.ConsumeRecipeStock(ctx, tx, id, orderNumber, principal.UserID, items); err != nil {
					return err
				}
			}
		}
		updated, err = tx.SetOrderStatus(ctx, id, current.Status, target)
		if errors.Is(err, repository.ErrConflict) {
			return ErrInvalidState
		}
		if err != nil {
			return err
		}
		// BR-ORD-09: record actor, from/to state and timestamp.
		if _, err := tx.CreateOrderStatusHistory(ctx, db.CreateOrderStatusHistoryParams{
			OrderID:    id,
			FromStatus: sql.NullString{String: current.Status, Valid: true},
			ToStatus:   target,
			ActorID:    nullInt64(&principal.UserID),
			Reason:     forceReason,
		}); err != nil {
			return fmt.Errorf("record order status history: %w", err)
		}
		// BR-AUD-01: forced completion is audited in the same transaction.
		if forced {
			if _, err := tx.CreateAuditLog(ctx, db.CreateAuditLogParams{
				ActorID:       auditActorID(principal.UserID),
				Action:        "force_complete",
				Entity:        "order",
				EntityID:      nullInt64(&id),
				BeforeSummary: fmt.Sprintf("status=%s total=%s", current.Status, current.Total),
				AfterSummary:  fmt.Sprintf("status=completed reason=%s", forceReason),
			}); err != nil {
				return fmt.Errorf("record audit log: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return OrderView{}, err
	}
	order, err := s.loadOrder(ctx, updated.ID)
	if err != nil {
		return OrderView{}, serviceRepositoryError(err)
	}
	return redactPreparationOrder(principal, order), nil
}

// loadOrder assembles an order with its items, item modifiers, payments and
// status history.
func (s *orderService) loadOrder(ctx context.Context, id int64) (OrderView, error) {
	order, err := s.repository.GetOrder(ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	items, err := s.repository.ListOrderItems(ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	view := OrderView{Order: order, Items: make([]OrderItemView, 0, len(items))}
	for _, item := range items {
		modifierRows, err := s.repository.ListOrderItemModifiers(ctx, item.ID)
		if err != nil {
			return OrderView{}, err
		}
		view.Items = append(view.Items, OrderItemView{OrderItem: item, Modifiers: modifierRows})
	}
	payments, err := s.repository.ListOrderPayments(ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	view.Payments = payments
	history, err := s.repository.ListOrderStatusHistory(ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	view.History = history
	return view, nil
}

// Receipt returns the receipt-ready record for an order (BR-PAY-10).
func (s *orderService) Receipt(ctx context.Context, orderID int64) (Receipt, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return Receipt{}, err
	}
	settings, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return Receipt{}, fmt.Errorf("get shop settings: %w", err)
	}
	cashiers := make(map[int64]string)
	for _, payment := range order.Payments {
		if !payment.RecordedBy.Valid {
			continue
		}
		id := payment.RecordedBy.Int64
		if _, seen := cashiers[id]; seen {
			continue
		}
		if user, err := s.repository.GetUserByID(ctx, id); err == nil {
			cashiers[id] = user.DisplayName
		}
	}
	return Receipt{Order: order, Shop: settings, Cashiers: cashiers}, nil
}

func redactPreparationOrder(principal utils.Principal, order OrderView) OrderView {
	preparationOnly := principal.HasPermission("order.read.preparation_queue") &&
		!principal.HasPermission("order.read.all") &&
		!principal.HasPermission("order.read.assigned") &&
		!principal.HasPermission("order.read.own")
	if preparationOnly {
		// BR-PREP-02: the ticket keeps only the customer's name.
		order.CustomerEmail = nullString(nil)
		order.Payments = make([]db.Payment, 0)
	}
	return order
}

func priceModifiers(groups []ModifierGroupView, selectedIDs []int64) ([]db.OrderItemModifier, Money, error) {
	selected := make(map[int64]struct{}, len(selectedIDs))
	for _, id := range selectedIDs {
		if id < 1 {
			return nil, 0, fmt.Errorf("%w: invalid modifier ID", ErrInvalidInput)
		}
		if _, exists := selected[id]; exists {
			return nil, 0, fmt.Errorf("%w: duplicate modifier selection", ErrInvalidInput)
		}
		selected[id] = struct{}{}
	}
	modifiers := make([]db.OrderItemModifier, 0, len(selectedIDs))
	var total Money
	for _, group := range groups {
		var count int32
		for _, option := range group.Options {
			if _, exists := selected[option.ID]; !exists {
				continue
			}
			delete(selected, option.ID)
			count++
			priceDelta, err := utils.ParseMoney(option.PriceDelta)
			if err != nil {
				return nil, 0, err
			}
			total, err = addMoney(total, priceDelta)
			if err != nil {
				return nil, 0, err
			}
			modifiers = append(modifiers, db.OrderItemModifier{
				ModifierID: nullInt64(&option.ID), ModifierName: option.Name, PriceDelta: option.PriceDelta,
			})
		}
		if count < group.MinSelections || count > group.MaxSelections || (group.IsRequired && count == 0) {
			return nil, 0, fmt.Errorf("%w: invalid selections for %s", ErrInvalidInput, group.Name)
		}
	}
	if len(selected) > 0 {
		return nil, 0, fmt.Errorf("%w: modifier does not belong to product", ErrInvalidInput)
	}
	return modifiers, total, nil
}

func validOrderType(value string) bool {
	return value == OrderWalkIn || value == OrderTakeaway || value == OrderDineIn
}

func validOrderStatus(value string) bool {
	switch value {
	case OrderPending, OrderAccepted, OrderPreparing, OrderReady, OrderCompleted, OrderCancelled:
		return true
	default:
		return false
	}
}

// parseTaxRateOrZero parses a nullable tax-rate column, treating empty as zero.
func parseTaxRateOrZero(value string) (TaxRate, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	return utils.ParseTaxRate(value)
}

// parseMoneyOrZero parses a nullable money column, treating NULL/empty as zero.
func parseMoneyOrZero(value string) (Money, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	return utils.ParseMoney(value)
}

// clampPage applies default and maximum pagination bounds.
func clampPage(pageSize, pageOffset int32) (int32, int32) {
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}
	if pageOffset < 0 {
		pageOffset = 0
	}
	return pageSize, pageOffset
}

func int64Pointer(value int64) *int64 { return &value }

func stringPointer(value string) *string { return &value }

func nullInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func cleanedString(value *string) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func serviceRepositoryError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	if errors.Is(err, repository.ErrLastActiveAdmin) {
		return fmt.Errorf("%w: cannot remove the last active admin", ErrForbidden)
	}
	return err
}

// Order statuses and types stored as TEXT (see the CHECK constraints in the
// migrations).
const (
	OrderPending   = "pending"
	OrderAccepted  = "accepted"
	OrderPreparing = "preparing"
	OrderReady     = "ready"
	OrderCompleted = "completed"
	OrderCancelled = "cancelled"

	OrderWalkIn   = "walk_in"
	OrderTakeaway = "takeaway"
	OrderDineIn   = "dine_in"
)

// OrderView is an order row with its items, payments and status history
// assembled.
type OrderView struct {
	db.Order
	Items    []OrderItemView
	Payments []db.Payment
	History  []db.OrderStatusHistory
}

// OrderItemView is an order item row with its modifier selections assembled.
type OrderItemView struct {
	db.OrderItem
	Modifiers []db.OrderItemModifier
}

// Receipt is a paid order with the shop identity and cashier names needed to
// render a receipt (BR-PAY-10).
type Receipt struct {
	Order    OrderView
	Shop     db.ShopSetting
	Cashiers map[int64]string
}

type PlaceOrderInput struct {
	OrderType     string
	CustomerID    *int64
	CustomerName  *string
	CustomerEmail *string
	Notes         string
	PromotionCode string
	Items         []PlaceOrderItemInput
}

type PlaceOrderItemInput struct {
	ProductID           int64
	Quantity            int32
	ModifierIDs         []int64
	SpecialInstructions string
}

// ApplyPromotion attaches an active promotion to a pending order, recomputing
// the server-side totals (BR-PRICE-04, BR-PROMO-03).
func (s *orderService) ApplyPromotion(ctx context.Context, orderID int64, code string) (OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return OrderView{}, err
	}
	if err := requirePermission(principal, "promotion.apply"); err != nil {
		return OrderView{}, err
	}
	err = s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		order, err := tx.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return serviceRepositoryError(err)
		}
		if order.Status != OrderPending {
			return ErrInvalidState
		}
		exists, err := tx.PromotionUseExistsForOrder(ctx, orderID)
		if err != nil {
			return err
		}
		if exists || order.PromotionCode.Valid {
			return fmt.Errorf("%w: an order can have at most one promotion", ErrInvalidInput)
		}
		subtotal, err := utils.ParseMoney(order.Subtotal)
		if err != nil {
			return err
		}
		var customerID *int64
		if order.CustomerID.Valid {
			customerID = &order.CustomerID.Int64
		}
		promotion, discount, err := pricePromotion(ctx, tx, code, subtotal, customerID)
		if err != nil {
			return err
		}
		manual, err := parseMoneyOrZero(order.ManualDiscount)
		if err != nil {
			return err
		}
		taxRate, err := parseTaxRateOrZero(order.TaxRate)
		if err != nil {
			return err
		}
		if err := s.updatePendingTotals(ctx, tx, order, promotion.Code, discount, manual, taxRate); err != nil {
			return err
		}
		_, err = tx.CreatePromotionUse(ctx, db.CreatePromotionUseParams{
			PromotionID: promotion.ID, OrderID: orderID, CustomerID: order.CustomerID,
		})
		return err
	})
	if err != nil {
		return OrderView{}, err
	}
	order, err := s.loadOrder(ctx, orderID)
	if err != nil {
		return OrderView{}, serviceRepositoryError(err)
	}
	return order, nil
}

// ApplyManualDiscount sets an admin-only manual discount on a pending order
// (BR-PRICE-04). The change is audited.
func (s *orderService) ApplyManualDiscount(ctx context.Context, orderID int64, amount, reason string) (OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return OrderView{}, err
	}
	if !principal.HasRole(OrderAdmin) {
		return OrderView{}, ErrForbidden
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return OrderView{}, fmt.Errorf("%w: discount reason is required", ErrInvalidInput)
	}
	manual, err := utils.ParseMoney(amount)
	if err != nil || manual < 0 {
		return OrderView{}, fmt.Errorf("%w: invalid discount amount", ErrInvalidInput)
	}
	err = s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		order, err := tx.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return serviceRepositoryError(err)
		}
		if order.Status != OrderPending {
			return ErrInvalidState
		}
		subtotal, err := utils.ParseMoney(order.Subtotal)
		if err != nil {
			return err
		}
		promotion, err := parseMoneyOrZero(order.PromotionDiscount)
		if err != nil {
			return err
		}
		if manual+promotion > subtotal {
			return fmt.Errorf("%w: discount exceeds subtotal", ErrInvalidInput)
		}
		taxRate, err := parseTaxRateOrZero(order.TaxRate)
		if err != nil {
			return err
		}
		if err := s.updatePendingTotals(ctx, tx, order, order.PromotionCode.String, promotion, manual, taxRate); err != nil {
			return err
		}
		_, err = tx.CreateAuditLog(ctx, db.CreateAuditLogParams{
			ActorID: auditActorID(principal.UserID), Action: "manual_discount", Entity: "order",
			EntityID:      nullInt64(&orderID),
			BeforeSummary: fmt.Sprintf("manual_discount=%s", order.ManualDiscount),
			AfterSummary:  fmt.Sprintf("manual_discount=%s reason=%s", utils.FormatMoney(manual), reason),
		})
		return err
	})
	if err != nil {
		return OrderView{}, err
	}
	order, err := s.loadOrder(ctx, orderID)
	if err != nil {
		return OrderView{}, serviceRepositoryError(err)
	}
	return order, nil
}

func (s *orderService) updatePendingTotals(ctx context.Context, tx repository.OrderTx, order db.Order, promotionCode string, promotionDiscount, manualDiscount Money, taxRate utils.TaxRate) error {
	subtotal, err := utils.ParseMoney(order.Subtotal)
	if err != nil {
		return err
	}
	discount, err := addMoney(promotionDiscount, manualDiscount)
	if err != nil || discount > subtotal {
		return fmt.Errorf("%w: discount exceeds subtotal", ErrInvalidInput)
	}
	discounted, err := addMoney(subtotal, -discount)
	if err != nil {
		return err
	}
	tax, err := calculateTax(discounted, taxRate)
	if err != nil {
		return err
	}
	total, err := addMoney(discounted, tax)
	if err != nil {
		return err
	}
	code := sql.NullString{}
	if promotionCode != "" {
		code = sql.NullString{String: promotionCode, Valid: true}
	}
	_, err = tx.UpdatePendingOrderTotals(ctx, db.UpdatePendingOrderTotalsParams{
		ID: order.ID, Subtotal: utils.FormatMoney(subtotal),
		DiscountAmount: utils.FormatMoney(discount), TaxAmount: utils.FormatMoney(tax),
		Total: utils.FormatMoney(total), PromotionCode: code,
		PromotionDiscount: utils.FormatMoney(promotionDiscount),
		ManualDiscount:    utils.FormatMoney(manualDiscount),
	})
	return err
}
