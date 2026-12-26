package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// nowFunc is the injected clock, swappable in tests.
var nowFunc = time.Now

type reportService struct {
	repository repository.ReportsRepository
	inventory  repository.InventoryRepository
}

// ReportsService is the read-only reporting surface (FR-RPT).
type ReportsService interface {
	GetSalesSummary(ctx context.Context) (SalesSummary, error)
	GetDashboard(ctx context.Context) (Dashboard, error)
	SalesReport(ctx context.Context, start, end time.Time) (SalesReport, error)
	InventoryReport(ctx context.Context, start, end time.Time) (InventoryReport, error)
	FinancialReport(ctx context.Context, start, end time.Time) (FinancialReport, error)
	ExportSalesReportCSV(ctx context.Context, start, end time.Time) (string, error)
	ExportInventoryReportCSV(ctx context.Context, start, end time.Time) (string, error)
	ExportFinancialReportCSV(ctx context.Context, start, end time.Time) (string, error)
}

// NewReportService constructs a ReportsService backed by the given repository.
func NewReportService(repo repository.ReportsRepository, inventory repository.InventoryRepository) ReportsService {
	return &reportService{repository: repo, inventory: inventory}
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

	summary := SalesSummary{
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
	}
	// BR-RPT-06: cashiers only see today's figures.
	if !principal.HasRole(OrderAdmin) {
		summary.Yesterday = SalesSnapshot{}
		summary.Trend = []DayPoint{}
		summary.TopItems = []TopItem{}
		summary.Hours = []HourPoint{}
		summary.Refunds = RefundTotals{}
		summary.RecentRefunds = []RefundLine{}
		summary.Split = []PaymentMethodPoint{}
	}
	return summary, nil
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

// Dashboard is the role-shaped landing view (FR-DASH).
type Dashboard struct {
	Role               string
	Today              SalesSnapshot
	OrderCounts        []StatusCount
	LowStock           []db.ListLowStockInventoryRow
	RefundsToday       RefundTotals
	ExpensesToday      Money
	RecentOrders       []db.Order
	OpenOrders         int
	QueueSize          int
	OldestWaitingOrder *db.Order
	Split              []PaymentMethodPoint
}

// StatusCount is one order-status bucket.
type StatusCount struct {
	Status string
	Count  int
}

// SalesReport is a period sales report (FR-RPT-01).
type SalesReport struct {
	Currency          string
	Timezone          string
	Start             time.Time
	End               time.Time
	GrossSales        Money
	Refunds           Money
	NetSales          Money
	Discounts         Money
	OrderCount        int
	AverageOrderValue Money
	TopItems          []TopItem
	Split             []PaymentMethodPoint
	Trend             []DayPoint
}

// InventoryReport is a period inventory report (FR-RPT-02).
type InventoryReport struct {
	LowStock    []db.ListLowStockInventoryRow
	Stock       []db.ListInventoryItemsRow
	Movements   []db.StockMovement
	Consumption []ConsumptionLine
}

// ConsumptionLine is the recipe consumption of one ingredient by one product.
type ConsumptionLine struct {
	ProductName       string
	InventoryItemName string
	Unit              string
	Quantity          string
}

// FinancialReport is a period profit report (FR-RPT-03).
type FinancialReport struct {
	Currency      string
	Start         time.Time
	End           time.Time
	Revenue       Money
	Refunds       Money
	NetSales      Money
	Expenses      Money
	PurchaseCosts Money
	Profit        Money
}

// GetDashboard returns the role-shaped dashboard: admin sees everything,
// cashier a limited operational view, barista the preparation view, and
// customers have no dashboard (FR-DASH-01..04).
func (s *reportService) GetDashboard(ctx context.Context) (Dashboard, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	isAdmin := principal.HasRole(OrderAdmin)
	isCashier := principal.HasRole(OrderCashier) && !isAdmin
	isBarista := principal.HasRole(OrderBarista) && !isAdmin && !isCashier
	if !isAdmin && !isCashier && !isBarista {
		return Dashboard{}, ErrForbidden
	}
	loc, _, _, start, end, err := s.shopDay(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	dashboard := Dashboard{Role: "barista"}
	if isAdmin {
		dashboard.Role = "admin"
	} else if isCashier {
		dashboard.Role = "cashier"
	}

	// All roles get today's order counts (barista needs the queue mix).
	countRows, err := s.repository.OrderCountsByStatus(ctx, start, end)
	if err != nil {
		return Dashboard{}, fmt.Errorf("order counts: %w", err)
	}
	for _, row := range countRows {
		dashboard.OrderCounts = append(dashboard.OrderCounts, StatusCount{Status: row.Status, Count: int(row.Count)})
	}

	if isAdmin || isCashier {
		totals, err := s.periodTotals(ctx, start, end)
		if err != nil {
			return Dashboard{}, err
		}
		dashboard.Today = snapshot(totals)
		refundRow, err := s.repository.RefundTotals(ctx, start, end)
		if err != nil {
			return Dashboard{}, fmt.Errorf("refund totals: %w", err)
		}
		dashboard.RefundsToday, err = mapRefundTotals(refundRow)
		if err != nil {
			return Dashboard{}, err
		}
		open, err := s.repository.OpenOrderCount(ctx)
		if err != nil {
			return Dashboard{}, fmt.Errorf("open orders: %w", err)
		}
		dashboard.OpenOrders = int(open)
		recent, err := s.repository.RecentOrders(ctx, 5)
		if err != nil {
			return Dashboard{}, fmt.Errorf("recent orders: %w", err)
		}
		dashboard.RecentOrders = recent
		splitRows, err := s.repository.PaymentMethodTotals(ctx, start, end)
		if err != nil {
			return Dashboard{}, fmt.Errorf("payment totals: %w", err)
		}
		dashboard.Split, err = mapPaymentMethodPoints(splitRows)
		if err != nil {
			return Dashboard{}, err
		}
	}
	if isAdmin {
		low, err := s.inventory.ListLowStockInventory(ctx)
		if err != nil {
			return Dashboard{}, fmt.Errorf("low stock: %w", err)
		}
		dashboard.LowStock = low
		expense, err := s.repository.ExpenseTotal(ctx, localDate(start, loc), localDate(end, loc))
		if err != nil {
			return Dashboard{}, fmt.Errorf("expense total: %w", err)
		}
		dashboard.ExpensesToday, err = utils.ParseMoney(expense)
		if err != nil {
			return Dashboard{}, err
		}
	}
	if isAdmin || isBarista {
		queue, err := s.repository.PreparationQueueCount(ctx)
		if err != nil {
			return Dashboard{}, fmt.Errorf("queue size: %w", err)
		}
		dashboard.QueueSize = int(queue)
		oldest, err := s.repository.OldestWaitingOrder(ctx)
		if err != nil {
			if !errors.Is(err, repository.ErrNotFound) {
				return Dashboard{}, fmt.Errorf("oldest waiting order: %w", err)
			}
		} else {
			dashboard.OldestWaitingOrder = &oldest
		}
	}
	return dashboard, nil
}

// SalesReport returns a period sales report. Admins may query any range;
// cashiers are limited to today (BR-RPT-06).
func (s *reportService) SalesReport(ctx context.Context, start, end time.Time) (SalesReport, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return SalesReport{}, err
	}
	if err := requirePermission(principal, "report.sales.read"); err != nil {
		return SalesReport{}, err
	}
	start, end, err = s.authorizeRange(ctx, principal, start, end)
	if err != nil {
		return SalesReport{}, err
	}
	return s.buildSalesReport(ctx, start, end)
}

func (s *reportService) buildSalesReport(ctx context.Context, start, end time.Time) (SalesReport, error) {
	settings, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return SalesReport{}, fmt.Errorf("get shop settings: %w", err)
	}
	tzName := settings.Timezone
	if _, err := time.LoadLocation(tzName); err != nil || tzName == "" {
		tzName = "UTC"
	}
	totals, err := s.periodTotals(ctx, start, end)
	if err != nil {
		return SalesReport{}, err
	}
	discounts, err := s.repository.PeriodDiscounts(ctx, start, end)
	if err != nil {
		return SalesReport{}, fmt.Errorf("period discounts: %w", err)
	}
	discountMoney, err := utils.ParseMoney(discounts)
	if err != nil {
		return SalesReport{}, err
	}
	topRows, err := s.repository.TopItems(ctx, start, end, 10)
	if err != nil {
		return SalesReport{}, fmt.Errorf("top items: %w", err)
	}
	topItems, err := mapTopItems(topRows)
	if err != nil {
		return SalesReport{}, err
	}
	splitRows, err := s.repository.PaymentMethodTotals(ctx, start, end)
	if err != nil {
		return SalesReport{}, fmt.Errorf("payment method totals: %w", err)
	}
	split, err := mapPaymentMethodPoints(splitRows)
	if err != nil {
		return SalesReport{}, err
	}
	trendRows, err := s.repository.SalesTrendRange(ctx, start, end, tzName)
	if err != nil {
		return SalesReport{}, fmt.Errorf("sales trend: %w", err)
	}
	trend := make([]DayPoint, 0, len(trendRows))
	for _, row := range trendRows {
		net, err := utils.ParseMoney(row.NetSales)
		if err != nil {
			return SalesReport{}, err
		}
		trend = append(trend, DayPoint{Day: row.Day, NetSales: net, OrderCount: int(row.OrderCount)})
	}
	report := SalesReport{
		Currency: settings.Currency, Timezone: tzName, Start: start, End: end,
		GrossSales: totals.GrossSales, Refunds: totals.Refunds,
		NetSales:  totals.GrossSales - totals.Refunds,
		Discounts: discountMoney, OrderCount: totals.OrderCount,
		AverageOrderValue: averageOrderValue(totals.GrossSales-totals.Refunds, totals.OrderCount),
		TopItems:          topItems, Split: split, Trend: trend,
	}
	return report, nil
}

// InventoryReport is admin-only (BR-RPT-06).
func (s *reportService) InventoryReport(ctx context.Context, start, end time.Time) (InventoryReport, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return InventoryReport{}, err
	}
	if err := requirePermission(principal, "report.inventory.read"); err != nil {
		return InventoryReport{}, err
	}
	if !end.After(start) {
		return InventoryReport{}, fmt.Errorf("%w: end must be after start", ErrInvalidInput)
	}
	low, err := s.inventory.ListLowStockInventory(ctx)
	if err != nil {
		return InventoryReport{}, fmt.Errorf("low stock: %w", err)
	}
	stock, err := s.inventory.ListInventoryItems(ctx)
	if err != nil {
		return InventoryReport{}, fmt.Errorf("inventory items: %w", err)
	}
	movements, err := s.repository.StockMovementsInRange(ctx, start, end, 500)
	if err != nil {
		return InventoryReport{}, fmt.Errorf("stock movements: %w", err)
	}
	consumptionRows, err := s.repository.ProductConsumption(ctx, start, end)
	if err != nil {
		return InventoryReport{}, fmt.Errorf("product consumption: %w", err)
	}
	consumption := make([]ConsumptionLine, 0, len(consumptionRows))
	for _, row := range consumptionRows {
		consumption = append(consumption, ConsumptionLine{
			ProductName: row.ProductName, InventoryItemName: row.InventoryItemName,
			Unit: row.Unit, Quantity: row.Quantity,
		})
	}
	return InventoryReport{LowStock: low, Stock: stock, Movements: movements, Consumption: consumption}, nil
}

// FinancialReport is admin-only (BR-RPT-06, BR-RPT-03).
func (s *reportService) FinancialReport(ctx context.Context, start, end time.Time) (FinancialReport, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return FinancialReport{}, err
	}
	if err := requirePermission(principal, "report.financial.read"); err != nil {
		return FinancialReport{}, err
	}
	if !end.After(start) {
		return FinancialReport{}, fmt.Errorf("%w: end must be after start", ErrInvalidInput)
	}
	settings, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return FinancialReport{}, fmt.Errorf("get shop settings: %w", err)
	}
	totals, err := s.periodTotals(ctx, start, end)
	if err != nil {
		return FinancialReport{}, err
	}
	loc, err := shopLocation(settings.Timezone)
	if err != nil {
		return FinancialReport{}, err
	}
	// Expenses are date-only and belong to the shop timezone (BR-EXP-03).
	expensesRaw, err := s.repository.ExpenseTotal(ctx, localDate(start, loc), localDate(end, loc))
	if err != nil {
		return FinancialReport{}, fmt.Errorf("expense total: %w", err)
	}
	expenses, err := utils.ParseMoney(expensesRaw)
	if err != nil {
		return FinancialReport{}, err
	}
	purchasesRaw, err := s.repository.PurchaseCostTotal(ctx, start, end)
	if err != nil {
		return FinancialReport{}, fmt.Errorf("purchase cost total: %w", err)
	}
	purchases, err := utils.ParseMoney(purchasesRaw)
	if err != nil {
		return FinancialReport{}, err
	}
	net := totals.GrossSales - totals.Refunds
	profit, err := addMoney(net, -expenses, -purchases)
	if err != nil {
		return FinancialReport{}, err
	}
	return FinancialReport{
		Currency: settings.Currency, Start: start, End: end,
		Revenue: totals.GrossSales, Refunds: totals.Refunds, NetSales: net,
		Expenses: expenses, PurchaseCosts: purchases, Profit: profit,
	}, nil
}

// csvExporter writes CSV records to a strings.Builder via encoding/csv,
// so quoting follows CSV rules (doubled quotes; fields with commas,
// quotes or newlines are quoted) rather than Go string-literal escaping.
type csvExporter struct {
	b strings.Builder
	w *csv.Writer
}

func newCSVExporter() *csvExporter {
	e := &csvExporter{}
	e.w = csv.NewWriter(&e.b)
	return e
}

func (e *csvExporter) write(record ...string) error {
	return e.w.Write(record)
}

// blankLine separates report sections with an empty line.
func (e *csvExporter) blankLine() error {
	e.w.Flush()
	_, err := e.b.WriteString("\n")
	return err
}

func (e *csvExporter) finish() (string, error) {
	e.w.Flush()
	return e.b.String(), nil
}

// ExportSalesReportCSV renders the sales report as CSV (FR-RPT-05).
func (s *reportService) ExportSalesReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	report, err := s.SalesReport(ctx, start, end)
	if err != nil {
		return "", err
	}
	e := newCSVExporter()
	if err := e.write("metric", "value"); err != nil {
		return "", err
	}
	for _, row := range [][2]string{
		{"currency", report.Currency},
		{"start", report.Start.Format(time.RFC3339)},
		{"end", report.End.Format(time.RFC3339)},
		{"gross_sales", utils.FormatMoney(report.GrossSales)},
		{"refunds", utils.FormatMoney(report.Refunds)},
		{"net_sales", utils.FormatMoney(report.NetSales)},
		{"discounts", utils.FormatMoney(report.Discounts)},
		{"order_count", strconv.Itoa(report.OrderCount)},
	} {
		if err := e.write(row[0], row[1]); err != nil {
			return "", err
		}
	}
	if err := e.blankLine(); err != nil {
		return "", err
	}
	if err := e.write("day", "net_sales", "order_count"); err != nil {
		return "", err
	}
	for _, point := range report.Trend {
		if err := e.write(point.Day, utils.FormatMoney(point.NetSales), strconv.Itoa(point.OrderCount)); err != nil {
			return "", err
		}
	}
	if err := e.blankLine(); err != nil {
		return "", err
	}
	if err := e.write("product", "quantity", "revenue"); err != nil {
		return "", err
	}
	for _, item := range report.TopItems {
		if err := e.write(item.ProductName, strconv.Itoa(item.Quantity), utils.FormatMoney(item.Revenue)); err != nil {
			return "", err
		}
	}
	return e.finish()
}

// shopDay returns the shop timezone and today's [start, end) bounds.
func (s *reportService) shopDay(ctx context.Context) (*time.Location, string, time.Time, time.Time, time.Time, error) {
	settings, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return nil, "", time.Time{}, time.Time{}, time.Time{}, fmt.Errorf("get shop settings: %w", err)
	}
	tzName := settings.Timezone
	loc, err := time.LoadLocation(tzName)
	if err != nil || tzName == "" {
		loc = time.UTC
		tzName = "UTC"
	}
	now := nowFunc()
	local := now.In(loc)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return loc, tzName, now, start, start.AddDate(0, 0, 1), nil
}

// authorizeRange clamps a requested reporting range: admins may query any
// range, cashiers only today's (BR-RPT-06).
func (s *reportService) authorizeRange(ctx context.Context, principal utils.Principal, start, end time.Time) (time.Time, time.Time, error) {
	if !end.After(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: end must be after start", ErrInvalidInput)
	}
	if principal.HasRole(OrderAdmin) {
		return start, end, nil
	}
	_, _, _, todayStart, tomorrowStart, err := s.shopDay(ctx)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if start.Before(todayStart) || end.After(tomorrowStart) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: cashiers can only report on today", ErrForbidden)
	}
	return start, end, nil
}

// localDate returns the shop-local calendar date of an instant as a UTC
// midnight, so date-only columns compare in the shop timezone.
func localDate(value time.Time, loc *time.Location) time.Time {
	local := value.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// shopLocation resolves the shop timezone, defaulting to UTC.
func shopLocation(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC, nil
	}
	return loc, nil
}

// ExportInventoryReportCSV renders the inventory report as CSV (FR-RPT-05).
func (s *reportService) ExportInventoryReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	report, err := s.InventoryReport(ctx, start, end)
	if err != nil {
		return "", err
	}
	e := newCSVExporter()
	if err := e.write("low_stock", "name", "unit", "quantity", "threshold"); err != nil {
		return "", err
	}
	for _, item := range report.LowStock {
		if err := e.write("true", item.Name, item.Unit, item.Quantity, item.LowStockThreshold); err != nil {
			return "", err
		}
	}
	if err := e.blankLine(); err != nil {
		return "", err
	}
	if err := e.write("stock", "name", "unit", "quantity", "threshold"); err != nil {
		return "", err
	}
	for _, item := range report.Stock {
		if err := e.write("false", item.Name, item.Unit, item.Quantity, item.LowStockThreshold); err != nil {
			return "", err
		}
	}
	if err := e.blankLine(); err != nil {
		return "", err
	}
	if err := e.write("movement", "item", "reason", "delta", "note", "created_at"); err != nil {
		return "", err
	}
	for _, movement := range report.Movements {
		if err := e.write("movement", strconv.FormatInt(movement.InventoryItemID, 10), movement.Reason, movement.QuantityDelta, movement.Note, movement.CreatedAt.Format(time.RFC3339)); err != nil {
			return "", err
		}
	}
	if err := e.blankLine(); err != nil {
		return "", err
	}
	if err := e.write("consumption", "product", "ingredient", "unit", "quantity"); err != nil {
		return "", err
	}
	for _, line := range report.Consumption {
		if err := e.write("consumption", line.ProductName, line.InventoryItemName, line.Unit, line.Quantity); err != nil {
			return "", err
		}
	}
	return e.finish()
}

// ExportFinancialReportCSV renders the financial report as CSV (FR-RPT-05).
func (s *reportService) ExportFinancialReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	report, err := s.FinancialReport(ctx, start, end)
	if err != nil {
		return "", err
	}
	e := newCSVExporter()
	if err := e.write("metric", "value"); err != nil {
		return "", err
	}
	for _, row := range [][2]string{
		{"currency", report.Currency},
		{"start", report.Start.Format(time.RFC3339)},
		{"end", report.End.Format(time.RFC3339)},
		{"revenue", utils.FormatMoney(report.Revenue)},
		{"refunds", utils.FormatMoney(report.Refunds)},
		{"net_sales", utils.FormatMoney(report.NetSales)},
		{"expenses", utils.FormatMoney(report.Expenses)},
		{"purchase_costs", utils.FormatMoney(report.PurchaseCosts)},
		{"profit", utils.FormatMoney(report.Profit)},
	} {
		if err := e.write(row[0], row[1]); err != nil {
			return "", err
		}
	}
	return e.finish()
}
