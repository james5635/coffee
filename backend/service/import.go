package service

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

const (
	demoNotes       = "report-demo"
	demoRefundNotes = "report-demo-refund"
	demoDays        = 45
)

var demoMethods = []string{"card", "cash", "card", "online", "cash", "card"}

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

// ImportReportDemo replaces the report demo dataset with a deterministic
// 45-day history. It is an admin data-import operation used by the seeder.
func (s *orderService) ImportReportDemo(ctx context.Context) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if err := requirePermission(principal, "report.sales.read"); err != nil {
		return err
	}
	if !principal.HasRole("admin") {
		return ErrForbidden
	}

	products, err := s.repository.ListProductsOrdered(ctx)
	if err != nil {
		return fmt.Errorf("list products: %w", err)
	}
	plan, err := buildReportPlan(time.Now(), products)
	if err != nil {
		return err
	}

	return s.repository.WithinOrderTx(ctx, func(tx repository.OrderTx) error {
		if err := tx.DeleteReportDemoPayments(ctx); err != nil {
			return fmt.Errorf("clear report demo payments: %w", err)
		}
		if err := tx.DeleteReportDemoOrders(ctx); err != nil {
			return fmt.Errorf("clear report demo orders: %w", err)
		}
		return insertReportPlan(ctx, tx, plan)
	})
}

// buildReportPlan creates the deterministic 45-day demo dataset: three
// orders per day at 07:15, 12:30 and 18:10 UTC, with a cancelled order every
// ten days, one failed and one pending payment, and three refunds against the
// most recent successful payments.
func buildReportPlan(now time.Time, products []db.ListProductsOrderedRow) (reportPlan, error) {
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
	orderTypes := []string{"takeaway", "dine_in", "walk_in"}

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
			var total Money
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
				lineTotal := price * Money(quantity)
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

// insertReportPlan writes a report plan inside an order transaction.
func insertReportPlan(ctx context.Context, tx repository.OrderTx, plan reportPlan) error {
	orderIDs := make([]int64, len(plan.Orders))
	paymentIDs := make([]int64, len(plan.Orders))
	for i, order := range plan.Orders {
		completedAt := sql.NullTime{}
		if order.Status == "completed" {
			completedAt = sql.NullTime{Time: order.CreatedAt.Add(15 * time.Minute), Valid: true}
		}
		row, err := tx.ImportOrder(ctx, db.ImportOrderParams{
			Status: order.Status, OrderType: order.OrderType,
			CustomerName: sql.NullString{String: "Report Demo", Valid: true},
			Notes:        demoNotes,
			Subtotal:     order.Total, DiscountAmount: "0.00", TaxAmount: "0.00",
			Total: order.Total, Currency: "USD",
			CreatedAt: order.CreatedAt, UpdatedAt: order.CreatedAt,
			CompletedAt: completedAt,
		})
		if err != nil {
			return fmt.Errorf("insert demo order: %w", err)
		}
		orderIDs[i] = row.ID
		for _, item := range order.Items {
			if _, err := tx.AddOrderItem(ctx, db.AddOrderItemParams{
				OrderID: row.ID, ProductID: sql.NullInt64{Int64: item.ProductID, Valid: true},
				ProductName: item.ProductName, Quantity: item.Quantity,
				UnitPrice: item.UnitPrice, LineTotal: item.LineTotal,
			}); err != nil {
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
		payment, err := tx.ImportPayment(ctx, db.ImportPaymentParams{
			OrderID: row.ID, Kind: "payment", Status: order.PaymentStatus,
			Method: order.PaymentMethod, Amount: order.Total,
			ExternalReference: sql.NullString{String: fmt.Sprintf("%s-%d", demoNotes, row.ID), Valid: true},
			CreatedAt:         order.CreatedAt, SettledAt: settledAt,
		})
		if err != nil {
			return fmt.Errorf("insert demo payment: %w", err)
		}
		paymentIDs[i] = payment.ID
	}
	for _, refund := range plan.Refunds {
		if paymentIDs[refund.OrderIndex] == 0 {
			continue
		}
		if _, err := tx.ImportPayment(ctx, db.ImportPaymentParams{
			OrderID: orderIDs[refund.OrderIndex], Kind: "refund", Status: "succeeded",
			Method: refund.Method, Amount: refund.Amount,
			ExternalReference: sql.NullString{String: fmt.Sprintf("%s-%d", demoRefundNotes, orderIDs[refund.OrderIndex]), Valid: true},
			CreatedAt:         refund.CreatedAt, SettledAt: sql.NullTime{Time: refund.CreatedAt, Valid: true},
		}); err != nil {
			return fmt.Errorf("insert demo refund: %w", err)
		}
	}
	return nil
}
