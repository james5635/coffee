package resolver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/service"
)

// fakeReportsService is a test double for service.ReportsService used by the
// GraphQL resolver tests.
type fakeReportsService struct {
	summary service.SalesSummary
	err     error
}

func (f *fakeReportsService) GetSalesSummary(ctx context.Context) (service.SalesSummary, error) {
	return f.summary, f.err
}

func TestSalesSummaryResolverMapsPayload(t *testing.T) {
	svc := &fakeReportsService{
		summary: service.SalesSummary{
			Currency: "USD",
			Timezone: "UTC",
			Today: service.SalesSnapshot{
				NetSales:          service.Money(1299),
				GrossSales:        service.Money(1500),
				OrderCount:        2,
				AverageOrderValue: service.Money(650),
				RefundCount:       1,
				RefundTotal:       service.Money(201),
			},
			Yesterday: service.SalesSnapshot{
				NetSales:          service.Money(1100),
				GrossSales:        service.Money(1300),
				OrderCount:        1,
				AverageOrderValue: service.Money(1100),
				RefundCount:       0,
				RefundTotal:       0,
			},
			Trend: []service.DayPoint{
				{Day: "2026-11-01", NetSales: service.Money(1299), OrderCount: 3},
			},
			TopItems: []service.TopItem{
				{ProductName: "Latte", Quantity: 5, Revenue: service.Money(2495)},
			},
			Hours: []service.HourPoint{
				{Hour: 14, OrderCount: 7},
			},
			Split: []service.PaymentMethodPoint{
				{Method: service.PaymentCash, Count: 4, Amount: service.Money(5000)},
			},
			Refunds: service.RefundTotals{
				Count: 2,
				Total: service.Money(950),
			},
			RecentRefunds: []service.RefundLine{
				{OrderNumber: 42, Amount: service.Money(500), CreatedAt: time.Date(2026, 11, 1, 14, 30, 0, 0, time.UTC)},
			},
		},
	}
	r := &queryResolver{&Resolver{Reports: svc}}

	payload, err := r.SalesSummary(context.Background())
	if err != nil {
		t.Fatalf("SalesSummary: %v", err)
	}
	if payload.Currency != "USD" {
		t.Errorf("Currency = %q, want %q", payload.Currency, "USD")
	}
	if payload.Timezone != "UTC" {
		t.Errorf("Timezone = %q, want %q", payload.Timezone, "UTC")
	}
	if payload.Today.NetSales != "12.99" {
		t.Errorf("Today.NetSales = %q, want %q", payload.Today.NetSales, "12.99")
	}
	if payload.Today.GrossSales != "15.00" {
		t.Errorf("Today.GrossSales = %q, want %q", payload.Today.GrossSales, "15.00")
	}
	if payload.Today.OrderCount != 2 {
		t.Errorf("Today.OrderCount = %d, want 2", payload.Today.OrderCount)
	}
	if payload.Today.AverageOrderValue != "6.50" {
		t.Errorf("Today.AverageOrderValue = %q, want %q", payload.Today.AverageOrderValue, "6.50")
	}
	if payload.Today.RefundCount != 1 {
		t.Errorf("Today.RefundCount = %d, want 1", payload.Today.RefundCount)
	}
	if payload.Today.RefundTotal != "2.01" {
		t.Errorf("Today.RefundTotal = %q, want %q", payload.Today.RefundTotal, "2.01")
	}
	if payload.Yesterday.NetSales != "11.00" {
		t.Errorf("Yesterday.NetSales = %q, want %q", payload.Yesterday.NetSales, "11.00")
	}
	if len(payload.Trend) != 1 || payload.Trend[0].Day != "2026-11-01" || payload.Trend[0].NetSales != "12.99" || payload.Trend[0].OrderCount != 3 {
		t.Errorf("Trend = %+v, want day 2026-11-01 netSales 12.99 orders 3", payload.Trend)
	}
	if len(payload.TopItems) != 1 || payload.TopItems[0].ProductName != "Latte" || payload.TopItems[0].Quantity != 5 || payload.TopItems[0].Revenue != "24.95" {
		t.Errorf("TopItems = %+v, want Latte x5 revenue 24.95", payload.TopItems)
	}
	if len(payload.Hours) != 1 || payload.Hours[0].Hour != 14 || payload.Hours[0].OrderCount != 7 {
		t.Errorf("Hours = %+v, want hour 14 count 7", payload.Hours)
	}
	if len(payload.Split) != 1 || payload.Split[0].Method != "CASH" || payload.Split[0].Count != 4 || payload.Split[0].Amount != "50.00" {
		t.Errorf("Split = %+v, want CASH x4 amount 50.00", payload.Split)
	}
	if payload.Refunds.Count != 2 || payload.Refunds.Total != "9.50" {
		t.Errorf("Refunds = %+v, want count 2 total 9.50", payload.Refunds)
	}
	if len(payload.Refunds.Recent) != 1 || payload.Refunds.Recent[0].OrderNumber != "42" || payload.Refunds.Recent[0].Amount != "5.00" {
		t.Errorf("Refunds.Recent = %+v, want orderNumber 42 amount 5.00", payload.Refunds.Recent)
	}
	wantCreatedAt := time.Date(2026, 11, 1, 14, 30, 0, 0, time.UTC)
	if !payload.Refunds.Recent[0].CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("Refunds.Recent[0].CreatedAt = %v, want %v", payload.Refunds.Recent[0].CreatedAt, wantCreatedAt)
	}
}

func TestSalesSummaryResolverPropagatesForbidden(t *testing.T) {
	svc := &fakeReportsService{err: fmt.Errorf("denied: %w", service.ErrForbidden)}
	r := &queryResolver{&Resolver{Reports: svc}}

	_, err := r.SalesSummary(context.Background())
	if !errors.Is(err, service.ErrForbidden) {
		t.Errorf("SalesSummary: expected %v, got %v", service.ErrForbidden, err)
	}

	presenter := ErrorPresenter(slog.Default())
	gqlErr := presenter(context.Background(), err)
	code, _ := gqlErr.Extensions["code"].(string)
	if code != "FORBIDDEN" {
		t.Errorf("extensions.code = %q, want %q", code, "FORBIDDEN")
	}
}

func (f *fakeReportsService) GetDashboard(ctx context.Context) (service.Dashboard, error) {
	return service.Dashboard{}, f.err
}

func (f *fakeReportsService) SalesReport(ctx context.Context, start, end time.Time) (service.SalesReport, error) {
	return service.SalesReport{}, f.err
}

func (f *fakeReportsService) InventoryReport(ctx context.Context, start, end time.Time) (service.InventoryReport, error) {
	return service.InventoryReport{}, f.err
}

func (f *fakeReportsService) FinancialReport(ctx context.Context, start, end time.Time) (service.FinancialReport, error) {
	return service.FinancialReport{}, f.err
}

func (f *fakeReportsService) ExportSalesReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	return "", f.err
}

func (f *fakeReportsService) ExportInventoryReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	return "", f.err
}

func (f *fakeReportsService) ExportFinancialReportCSV(ctx context.Context, start, end time.Time) (string, error) {
	return "", f.err
}
