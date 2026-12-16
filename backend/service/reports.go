package service

import (
	"context"
	"fmt"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// nowFunc is the injected clock, swappable in tests.
var nowFunc = time.Now

type reportService struct {
	repository repository.ReportsRepository
}

// ReportsService is the read-only sales reports surface.
type ReportsService interface {
	GetSalesSummary(ctx context.Context) (SalesSummary, error)
}

// NewReportService constructs a ReportsService backed by the given repository.
func NewReportService(repo repository.ReportsRepository) ReportsService {
	return &reportService{repository: repo}
}

func (s *reportService) GetSalesSummary(ctx context.Context) (SalesSummary, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return SalesSummary{}, err
	}
	if err := requirePermission(principal, "report.sales.read"); err != nil {
		return SalesSummary{}, err
	}

	settings, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("get shop settings: %w", err)
	}

	tzName := settings.Timezone
	loc, err := time.LoadLocation(tzName)
	if err != nil || tzName == "" {
		loc = time.UTC
		tzName = "UTC"
	}

	now := nowFunc()
	todayStart := time.Date(
		now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(),
		0, 0, 0, 0, loc,
	)
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	yesterdayStart := todayStart.AddDate(0, 0, -1)
	// trailing 7 calendar days ending today: [todayStart-6, tomorrowStart)
	start7 := todayStart.AddDate(0, 0, -6)
	// trailing 30 calendar days ending today: [todayStart-29, tomorrowStart)
	start30 := todayStart.AddDate(0, 0, -29)

	today, err := s.periodTotals(ctx, todayStart, tomorrowStart)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("period totals today: %w", err)
	}
	yesterday, err := s.periodTotals(ctx, yesterdayStart, todayStart)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("period totals yesterday: %w", err)
	}

	trendRows, err := s.repository.SalesTrend(ctx, tzName, 7)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("sales trend: %w", err)
	}
	trend, err := mapTrend(trendRows)
	if err != nil {
		return SalesSummary{}, err
	}

	// Top 5 items over the trailing 7 calendar days ending today.
	topRows, err := s.repository.TopItems(ctx, start7, tomorrowStart, 5)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("top items: %w", err)
	}
	topItems, err := mapTopItems(topRows)
	if err != nil {
		return SalesSummary{}, err
	}

	// Orders by hour over the trailing 7 calendar days ending today, zero-filled 0–23.
	hourRows, err := s.repository.HourlyOrderCounts(ctx, start7, tomorrowStart, tzName)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("hourly order counts: %w", err)
	}

	// Refunds and payment split over the trailing 30 calendar days ending today.
	refundTotalsRow, err := s.repository.RefundTotals(ctx, start30, tomorrowStart)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("refund totals: %w", err)
	}
	refunds, err := mapRefundTotals(refundTotalsRow)
	if err != nil {
		return SalesSummary{}, err
	}

	recentRows, err := s.repository.RecentRefunds(ctx, 5)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("recent refunds: %w", err)
	}
	recentRefunds, err := mapRecentRefunds(recentRows)
	if err != nil {
		return SalesSummary{}, err
	}

	splitRows, err := s.repository.PaymentMethodTotals(ctx, start30, tomorrowStart)
	if err != nil {
		return SalesSummary{}, fmt.Errorf("payment method totals: %w", err)
	}
	split, err := mapPaymentMethodPoints(splitRows)
	if err != nil {
		return SalesSummary{}, err
	}

	return SalesSummary{
		Currency:      settings.Currency,
		Timezone:      settings.Timezone,
		Today:         snapshot(today),
		Yesterday:     snapshot(yesterday),
		Trend:         trend,
		TopItems:      topItems,
		Hours:         expandHours(hourRows),
		Refunds:       refunds,
		RecentRefunds: recentRefunds,
		Split:         split,
	}, nil
}

// periodTotals loads money totals and the order count for a period.
func (s *reportService) periodTotals(ctx context.Context, start, end time.Time) (PeriodTotals, error) {
	row, err := s.repository.PeriodTotals(ctx, start, end)
	if err != nil {
		return PeriodTotals{}, err
	}
	orderCount, err := s.repository.PeriodOrderCount(ctx, start, end)
	if err != nil {
		return PeriodTotals{}, err
	}
	gross, err := utils.ParseMoney(row.Gross)
	if err != nil {
		return PeriodTotals{}, fmt.Errorf("period totals gross: %w", err)
	}
	refunded, err := utils.ParseMoney(row.Refunds)
	if err != nil {
		return PeriodTotals{}, fmt.Errorf("period totals refunds: %w", err)
	}
	return PeriodTotals{
		GrossSales: gross, Refunds: refunded,
		RefundCount: int(row.RefundCount), OrderCount: int(orderCount),
	}, nil
}

func mapTrend(rows []db.SalesTrendRow) ([]DayPoint, error) {
	points := make([]DayPoint, 0, len(rows))
	for _, row := range rows {
		netSales, err := utils.ParseMoney(row.NetSales)
		if err != nil {
			return nil, fmt.Errorf("sales trend day %q: %w", row.Day, err)
		}
		points = append(points, DayPoint{Day: row.Day, NetSales: netSales, OrderCount: int(row.OrderCount)})
	}
	return points, nil
}

func mapTopItems(rows []db.TopItemsRow) ([]TopItem, error) {
	items := make([]TopItem, 0, len(rows))
	for _, row := range rows {
		revenue, err := utils.ParseMoney(row.Revenue)
		if err != nil {
			return nil, fmt.Errorf("top item %q: %w", row.ProductName, err)
		}
		items = append(items, TopItem{ProductName: row.ProductName, Quantity: int(row.Quantity), Revenue: revenue})
	}
	return items, nil
}

func mapPaymentMethodPoints(rows []db.PaymentMethodTotalsRow) ([]PaymentMethodPoint, error) {
	points := make([]PaymentMethodPoint, 0, len(rows))
	for _, row := range rows {
		amount, err := utils.ParseMoney(row.Amount)
		if err != nil {
			return nil, fmt.Errorf("payment method %q: %w", row.Method, err)
		}
		points = append(points, PaymentMethodPoint{Method: row.Method, Count: int(row.Count), Amount: amount})
	}
	return points, nil
}

func mapRefundTotals(row db.RefundTotalsRow) (RefundTotals, error) {
	total, err := utils.ParseMoney(row.Total)
	if err != nil {
		return RefundTotals{}, fmt.Errorf("refund totals: %w", err)
	}
	return RefundTotals{Count: int(row.Count), Total: total}, nil
}

func mapRecentRefunds(rows []db.RecentRefundsRow) ([]RefundLine, error) {
	lines := make([]RefundLine, 0, len(rows))
	for _, row := range rows {
		amount, err := utils.ParseMoney(row.Amount)
		if err != nil {
			return nil, fmt.Errorf("recent refund: %w", err)
		}
		var orderNumber int64
		if row.OrderNumber.Valid {
			orderNumber = row.OrderNumber.Int64
		}
		lines = append(lines, RefundLine{OrderNumber: orderNumber, Amount: amount, CreatedAt: row.CreatedAt})
	}
	return lines, nil
}

func snapshot(p PeriodTotals) SalesSnapshot {
	net := p.GrossSales - p.Refunds
	return SalesSnapshot{
		NetSales:          net,
		GrossSales:        p.GrossSales,
		OrderCount:        p.OrderCount,
		AverageOrderValue: averageOrderValue(net, p.OrderCount),
		RefundCount:       p.RefundCount,
		RefundTotal:       p.Refunds,
	}
}

// averageOrderValue returns net/orderCount in cents, rounded half-up.
// The rounding is sign-aware: a remainder of at least half the divisor rounds
// away from zero, so negative nets round correctly (e.g. -350¢/3 → -117¢,
// not -116¢). Zero orders ⇒ 0¢. Integer math only — no floats.
func averageOrderValue(net Money, orders int) Money {
	if orders <= 0 {
		return 0
	}
	n := int64(net)
	o := int64(orders)
	q := n / o // truncates toward zero
	r := n % o // same sign as n
	// half-up: a remainder of at least half the divisor rounds away from zero
	if 2*r >= o || 2*r <= -o {
		if n >= 0 {
			q++
		} else {
			q--
		}
	}
	return Money(q)
}

// expandHours returns a fixed 0–23 slice, zero-filling hours absent from rows.
func expandHours(rows []db.HourlyOrderCountsRow) []HourPoint {
	counts := make(map[int]int, len(rows))
	for _, r := range rows {
		counts[int(r.Hour)] = int(r.OrderCount)
	}
	out := make([]HourPoint, 24)
	for h := 0; h < 24; h++ {
		out[h] = HourPoint{Hour: h, OrderCount: counts[h]}
	}
	return out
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
