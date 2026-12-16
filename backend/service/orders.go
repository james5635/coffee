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

type orderService struct{ repository repository.OrderRepository }

func NewOrderService(repo repository.OrderRepository) OrderService {
	return &orderService{repository: repo}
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
	principal, authenticated := utils.PrincipalFromContext(ctx)
	if authenticated {
		if err := requirePermission(principal, "order.create"); err != nil {
			return OrderView{}, err
		}
	}

	var created OrderView
	err := s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		settings, err := tx.GetShopSettings(ctx)
		if err != nil {
			return fmt.Errorf("get shop settings: %w", err)
		}
		taxRate, err := utils.ParseTaxRate(settings.TaxRate)
		if err != nil {
			return err
		}
		var customer *db.Customer
		if authenticated && principal.HasRole("customer") {
			resolved, err := tx.GetOrCreateCustomer(ctx, principal.UserID)
			if err != nil {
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

		tax, err := calculateTax(subtotal, taxRate)
		if err != nil {
			return err
		}
		total, err := addMoney(subtotal, tax)
		if err != nil {
			return err
		}
		params := db.CreateOrderParams{
			OrderType: input.OrderType, Notes: strings.TrimSpace(input.Notes),
			Subtotal: utils.FormatMoney(subtotal), TaxAmount: utils.FormatMoney(tax),
			Total: utils.FormatMoney(total), Currency: settings.Currency,
		}
		if customer != nil {
			params.CustomerID = nullInt64(&customer.ID)
			params.CustomerName = nullString(&customer.DisplayName)
			params.CustomerEmail = customer.Email
		} else {
			params.CustomerName = nullString(cleanedString(input.CustomerName))
			params.CustomerEmail = nullString(cleanedString(input.CustomerEmail))
		}
		if authenticated && isStaff(principal) && !principal.HasRole("customer") {
			params.CreatedBy = nullInt64(&principal.UserID)
		}
		order, err := tx.CreateOrder(ctx, params)
		if err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		created = OrderView{Order: order, Items: make([]OrderItemView, 0, len(lines)), Payments: make([]db.Payment, 0)}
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

func (s *orderService) PreparationQueue(ctx context.Context) ([]OrderView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "order.read.preparation_queue"); err != nil {
		return nil, err
	}
	rows, err := s.repository.ListPreparationQueue(ctx)
	if err != nil {
		return nil, err
	}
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

func (s *orderService) AdvanceStatus(ctx context.Context, id int64, target string) (OrderView, error) {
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
		if target == OrderCancelled {
			if err := requirePermission(principal, "order.cancel"); err != nil {
				return err
			}
			if principal.HasRole("customer") && !isStaff(principal) {
				if current.Status != OrderPending {
					return ErrInvalidState
				}
				customer, err := tx.GetCustomerByUserID(ctx, principal.UserID)
				if err != nil || !current.CustomerID.Valid || current.CustomerID.Int64 != customer.ID {
					return ErrForbidden
				}
			} else if !isStaff(principal) || (current.Status != OrderPending && current.Status != OrderAccepted) {
				return ErrInvalidState
			}
		} else {
			if err := requirePermission(principal, "order.update_status"); err != nil {
				return err
			}
			if isBaristaOnly(principal) && !validBaristaTransition(current.Status, target) {
				return ErrForbidden
			}
		}
		if !validTransition(current.Status, target) {
			return ErrInvalidState
		}
		updated, err = tx.SetOrderStatus(ctx, id, current.Status, target)
		if errors.Is(err, repository.ErrConflict) {
			return ErrInvalidState
		}
		return err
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

// loadOrder assembles an order with its items, item modifiers and payments.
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
	return view, nil
}

func redactPreparationOrder(principal utils.Principal, order OrderView) OrderView {
	preparationOnly := principal.HasPermission("order.read.preparation_queue") &&
		!principal.HasPermission("order.read.all") &&
		!principal.HasPermission("order.read.assigned") &&
		!principal.HasPermission("order.read.own")
	if preparationOnly {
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
	return value == OrderTakeaway || value == OrderDineIn || value == OrderDelivery
}

func validTransition(current, target string) bool {
	switch current {
	case OrderPending:
		return target == OrderAccepted || target == OrderCancelled
	case OrderAccepted:
		return target == OrderPreparing || target == OrderCancelled
	case OrderPreparing:
		return target == OrderReady
	case OrderReady:
		return target == OrderCompleted
	default:
		return false
	}
}

func validBaristaTransition(current, target string) bool {
	return (current == OrderAccepted && target == OrderPreparing) ||
		(current == OrderPreparing && target == OrderReady) ||
		(current == OrderReady && target == OrderCompleted)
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

	OrderTakeaway = "takeaway"
	OrderDineIn   = "dine_in"
	OrderDelivery = "delivery"
)

// OrderView is an order row with its items and payments assembled.
type OrderView struct {
	db.Order
	Items    []OrderItemView
	Payments []db.Payment
}

// OrderItemView is an order item row with its modifier selections assembled.
type OrderItemView struct {
	db.OrderItem
	Modifiers []db.OrderItemModifier
}

type PlaceOrderInput struct {
	OrderType     string
	CustomerName  *string
	CustomerEmail *string
	Notes         string
	Items         []PlaceOrderItemInput
}

type PlaceOrderItemInput struct {
	ProductID           int64
	Quantity            int32
	ModifierIDs         []int64
	SpecialInstructions string
}
