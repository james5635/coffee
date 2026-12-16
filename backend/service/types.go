package service

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
)

// Money stores currency values in the database's two-decimal scale (cents).
type Money int64

// TaxRate stores a rate at the database's five-decimal scale (100000 = 100%).
type TaxRate int64

// Values for the TEXT columns constrained by CHECK in the migrations.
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

	PaymentKindPayment  = "payment"
	PaymentKindRefund   = "refund"
	PaymentStatusOK     = "succeeded"
	PaymentStatusFailed = "failed"

	PaymentCash   = "cash"
	PaymentCard   = "card"
	PaymentOnline = "online"
	PaymentOther  = "other"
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

// ProductView is a product row with its modifier groups assembled.
type ProductView struct {
	db.Product
	Groups []ModifierGroupView
}

// ModifierGroupView is a modifier group with its selectable options.
type ModifierGroupView struct {
	ID            int64
	Name          string
	MinSelections int32
	MaxSelections int32
	IsRequired    bool
	SortOrder     int32
	Options       []db.Modifier
}

type PaymentBalance struct {
	Paid     Money
	Refunded Money
}

func (b PaymentBalance) Net() Money { return b.Paid - b.Refunded }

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

type RecordPaymentInput struct {
	OrderID           int64
	Method            string
	Amount            Money
	ExternalReference *string
}

type IssueRefundInput struct {
	OrderID           int64
	Method            string
	Amount            Money
	ExternalReference *string
}

// Report aggregates assembled from generated sqlc rows.

type PeriodTotals struct {
	GrossSales  Money
	Refunds     Money
	RefundCount int
	OrderCount  int
}

type RefundTotals struct {
	Count int
	Total Money
}

type DayPoint struct {
	Day        string
	NetSales   Money
	OrderCount int
}

type TopItem struct {
	ProductName string
	Quantity    int
	Revenue     Money
}

type HourPoint struct {
	Hour       int
	OrderCount int
}

type PaymentMethodPoint struct {
	Method string
	Count  int
	Amount Money
}

type RefundLine struct {
	OrderNumber int64
	Amount      Money
	CreatedAt   time.Time
}

type SalesSnapshot struct {
	NetSales          Money
	GrossSales        Money
	OrderCount        int
	AverageOrderValue Money
	RefundCount       int
	RefundTotal       Money
}

type SalesSummary struct {
	Currency      string
	Timezone      string
	Today         SalesSnapshot
	Yesterday     SalesSnapshot
	Trend         []DayPoint
	TopItems      []TopItem
	Hours         []HourPoint
	Split         []PaymentMethodPoint
	Refunds       RefundTotals
	RecentRefunds []RefundLine
}

// ParseMoney parses a decimal string into cents.
func ParseMoney(value string) (Money, error) {
	parsed, err := parseScaled(value, 2)
	if err != nil {
		return 0, fmt.Errorf("invalid money value %q: %w", value, err)
	}
	if !parsed.IsInt64() {
		return 0, fmt.Errorf("money value %q is out of range", value)
	}
	return Money(parsed.Int64()), nil
}

// FormatMoney renders cents as a two-decimal string.
func FormatMoney(value Money) string {
	integer := big.NewInt(int64(value))
	negative := integer.Sign() < 0
	integer.Abs(integer)
	whole, cents := new(big.Int), new(big.Int)
	whole.QuoRem(integer, big.NewInt(100), cents)
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%s.%02d", sign, whole.String(), cents.Int64())
}

// ParseTaxRate parses a decimal string into the five-decimal rate scale.
func ParseTaxRate(value string) (TaxRate, error) {
	parsed, err := parseScaled(value, 5)
	if err != nil || !parsed.IsInt64() || parsed.Sign() < 0 || parsed.Cmp(big.NewInt(100000)) > 0 {
		return 0, fmt.Errorf("invalid tax rate %q", value)
	}
	return TaxRate(parsed.Int64()), nil
}

func parseScaled(value string, precision int) (*big.Int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, fmt.Errorf("empty value")
	}
	negative := strings.HasPrefix(value, "-")
	if negative || strings.HasPrefix(value, "+") {
		value = value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return nil, fmt.Errorf("invalid decimal format")
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return nil, fmt.Errorf("invalid decimal digit")
		}
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if len(fraction) > precision {
		return nil, fmt.Errorf("too many decimal places")
	}
	for _, r := range fraction {
		if r < '0' || r > '9' {
			return nil, fmt.Errorf("invalid decimal digit")
		}
	}
	fraction += strings.Repeat("0", precision-len(fraction))
	base := new(big.Int)
	if _, ok := base.SetString(parts[0], 10); !ok {
		return nil, fmt.Errorf("invalid integer part")
	}
	base.Mul(base, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(precision)), nil))
	if fraction != "" {
		decimalFraction := new(big.Int)
		decimalFraction.SetString(fraction, 10)
		base.Add(base, decimalFraction)
	}
	if negative {
		base.Neg(base)
	}
	return base, nil
}
