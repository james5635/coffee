package main

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/james5635/coffee/backend/utils"
)

const (
	demoNotes       = "report-demo"
	demoRefundNotes = "report-demo-refund"
	demoDays        = 45
)

var demoMethods = []string{"card", "cash", "card", "online", "cash", "card"}

type demoProduct struct {
	ID    int64
	Name  string
	Price string
}

type demoItem struct {
	ProductID   int64
	ProductName string
	Quantity    int32
	UnitPrice   string
	LineTotal   string
}

type demoOrder struct {
	Day           int
	Slot          int
	CreatedAt     time.Time
	Status        string
	OrderType     string
	Items         []demoItem
	Total         string
	PaymentStatus string // "", "succeeded", "failed" or "pending"
	PaymentMethod string
}

type demoRefund struct {
	OrderIndex int
	Method     string
	Amount     string
	CreatedAt  time.Time
}

type reportPlan struct {
	Orders  []demoOrder
	Refunds []demoRefund
}

// buildReportPlan creates the deterministic 45-day demo dataset: three
// orders per day at 07:15, 12:30 and 18:10 UTC, with a cancelled order every
// ten days, one failed and one pending payment, and three refunds against the
// most recent successful payments.
func buildReportPlan(now time.Time, products []demoProduct) (reportPlan, error) {
	if len(products) == 0 {
		return reportPlan{}, fmt.Errorf("no products to build the report demo from")
	}
	utc := now.UTC()
	today := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	slotTimes := []time.Duration{
		7*time.Hour + 15*time.Minute,
		12*time.Hour + 30*time.Minute,
		18*time.Hour + 10*time.Minute,
	}
	offsets := []int{0, 7, 13}
	orderTypes := []string{"takeaway", "dine_in", "delivery"}

	orders := make([]demoOrder, 0, demoDays*len(slotTimes))
	for day := 0; day < demoDays; day++ {
		for slot := 1; slot <= len(slotTimes); slot++ {
			createdAt := today.AddDate(0, 0, -day).Add(slotTimes[slot-1])
			cancelled := slot == 3 && day%10 == 4
			status := "completed"
			if cancelled {
				status = "cancelled"
			}
			itemCount := 1
			switch createdAt.Hour() {
			case 12:
				itemCount = 2
			case 18:
				itemCount = 3
			}
			items := make([]demoItem, 0, itemCount)
			var total utils.Money
			for j := 1; j <= itemCount; j++ {
				product := products[(day*3+slot+offsets[j-1])%len(products)]
				price, err := utils.ParseMoney(product.Price)
				if err != nil {
					return reportPlan{}, fmt.Errorf("product %d price: %w", product.ID, err)
				}
				quantity := int32(1)
				if j == 2 {
					quantity = 2
				}
				lineTotal := price * utils.Money(quantity)
				items = append(items, demoItem{
					ProductID: product.ID, ProductName: product.Name, Quantity: quantity,
					UnitPrice: utils.FormatMoney(price), LineTotal: utils.FormatMoney(lineTotal),
				})
				total += lineTotal
			}
			orders = append(orders, demoOrder{
				Day: day, Slot: slot, CreatedAt: createdAt, Status: status,
				OrderType: orderTypes[(day+slot)%len(orderTypes)], Items: items,
				Total: utils.FormatMoney(total),
			})
		}
	}

	// One completed order per 15 days gets a FAILED payment (earliest) and one
	// per 30 days a PENDING payment (latest); every other completed order is
	// paid successfully.
	failedIndex, pendingIndex := -1, -1
	for i := range orders {
		if orders[i].Status != "completed" {
			continue
		}
		if orders[i].Day%15 == 2 && (failedIndex == -1 || orders[i].CreatedAt.Before(orders[failedIndex].CreatedAt)) {
			failedIndex = i
		}
		if orders[i].Day%30 == 7 && (pendingIndex == -1 || orders[i].CreatedAt.After(orders[pendingIndex].CreatedAt)) {
			pendingIndex = i
		}
	}
	succeeded := make([]int, 0, len(orders))
	for i := range orders {
		if orders[i].Status != "completed" {
			continue
		}
		orders[i].PaymentMethod = demoMethods[(orders[i].Day+orders[i].Slot)%len(demoMethods)]
		switch i {
		case failedIndex:
			orders[i].PaymentStatus = "failed"
		case pendingIndex:
			orders[i].PaymentStatus = "pending"
		default:
			orders[i].PaymentStatus = "succeeded"
			succeeded = append(succeeded, i)
		}
	}

	// Refund 20% of the three most recent successful payments.
	sort.SliceStable(succeeded, func(a, b int) bool {
		return orders[succeeded[a]].CreatedAt.After(orders[succeeded[b]].CreatedAt)
	})
	if len(succeeded) > 3 {
		succeeded = succeeded[:3]
	}
	refunds := make([]demoRefund, 0, len(succeeded))
	for _, index := range succeeded {
		amount, err := utils.ParseMoney(orders[index].Total)
		if err != nil {
			return reportPlan{}, fmt.Errorf("order total %q: %w", orders[index].Total, err)
		}
		// 20% rounded half-up in minor units.
		refund := (amount*2 + 5) / 10
		if refund <= 0 {
			continue
		}
		refunds = append(refunds, demoRefund{
			OrderIndex: index, Method: orders[index].PaymentMethod,
			Amount: utils.FormatMoney(refund), CreatedAt: now,
		})
	}
	return reportPlan{Orders: orders, Refunds: refunds}, nil
}

// seedReportDemo regenerates the report demo rows. The previous demo data is
// deleted first, so the result is deterministic and idempotent.
func seedReportDemo(ctx context.Context, conn *sql.DB) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin report demo transaction: %w", err)
	}
	defer tx.Rollback()

	for _, statement := range []string{
		`DELETE FROM payments WHERE external_reference = 'report-demo'`,
		`DELETE FROM payments WHERE external_reference = 'report-demo-refund'`,
		`DELETE FROM payments WHERE order_id IN (SELECT id FROM orders WHERE notes = 'report-demo')`,
		`DELETE FROM orders WHERE notes = 'report-demo'`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("clear report demo: %w", err)
		}
	}

	products, err := loadDemoProducts(ctx, tx)
	if err != nil {
		return err
	}
	plan, err := buildReportPlan(time.Now(), products)
	if err != nil {
		return err
	}

	paymentIDs := make([]int64, len(plan.Orders))
	for i, order := range plan.Orders {
		completedAt := sql.NullTime{}
		if order.Status == "completed" {
			completedAt = sql.NullTime{Time: order.CreatedAt.Add(15 * time.Minute), Valid: true}
		}
		var orderID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO orders (
				status, order_type, customer_name, customer_email, notes,
				subtotal, discount_amount, tax_amount, total, currency,
				created_at, updated_at, completed_at
			)
			VALUES ($1, $2, 'Report Demo', NULL, 'report-demo', $3, 0, 0, $3, 'USD', $4, $4, $5)
			RETURNING id`,
			order.Status, order.OrderType, order.Total, order.CreatedAt, completedAt).Scan(&orderID); err != nil {
			return fmt.Errorf("insert demo order: %w", err)
		}
		for _, item := range order.Items {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price, line_total, special_instructions)
				VALUES ($1, $2, $3, $4, $5, $6, '')`,
				orderID, item.ProductID, item.ProductName, item.Quantity, item.UnitPrice, item.LineTotal); err != nil {
				return fmt.Errorf("insert demo order item: %w", err)
			}
		}
		if order.PaymentStatus == "" {
			continue
		}
		settledAt := sql.NullTime{}
		if order.PaymentStatus == "succeeded" {
			settledAt = sql.NullTime{Time: order.CreatedAt, Valid: true}
		}
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO payments (order_id, kind, status, method, amount, external_reference, created_at, settled_at)
			VALUES ($1, 'payment', $2, $3, $4, 'report-demo', $5, $6)
			RETURNING id`,
			orderID, order.PaymentStatus, order.PaymentMethod, order.Total, order.CreatedAt, settledAt).Scan(&paymentIDs[i]); err != nil {
			return fmt.Errorf("insert demo payment: %w", err)
		}
	}

	for _, refund := range plan.Refunds {
		paymentID := paymentIDs[refund.OrderIndex]
		if paymentID == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO payments (order_id, kind, status, method, amount, external_reference, created_at, settled_at)
			SELECT order_id, 'refund', 'succeeded', $2, $3, 'report-demo-refund', $4, $4
			FROM payments WHERE id = $1`,
			paymentID, refund.Method, refund.Amount, refund.CreatedAt); err != nil {
			return fmt.Errorf("insert demo refund: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit report demo transaction: %w", err)
	}
	return nil
}

func loadDemoProducts(ctx context.Context, tx *sql.Tx) ([]demoProduct, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, name, price FROM products ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	var products []demoProduct
	for rows.Next() {
		var product demoProduct
		if err := rows.Scan(&product.ID, &product.Name, &product.Price); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	return products, rows.Err()
}
