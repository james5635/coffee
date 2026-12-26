package service

import (
	"context"
	"encoding/csv"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"database/sql"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// fakeReportsRepository is an in-memory ReportsRepository following the
// fakeAuthRepository pattern (maps + mutex + ctx).
type fakeReportsRepository struct {
	mu            sync.Mutex
	settings      db.ShopSetting
	periodTotals  map[[2]int64]PeriodTotals
	trendRows     []DayPoint
	hourRows      []HourPoint
	splitRows     []PaymentMethodPoint
	refundTotals  map[[2]int64]RefundTotals
	recentRefunds []RefundLine
	topItems      []TopItem
	err           error

	// captured args, used to pin the service's window arguments.
	lastTopStart, lastTopEnd         time.Time
	lastTopLimit                     int32
	lastHourStart, lastHourEnd       time.Time
	lastHourTZ                       string
	lastRefundStart, lastRefundEnd   time.Time
	lastSplitStart, lastSplitEnd     time.Time
	lastExpenseStart, lastExpenseEnd time.Time
	expenseTotal                     string
	purchaseTotal                    string
	movements                        []db.StockMovement
	consumptionRows                  []db.ProductConsumptionRow
}

func newFakeReportsRepository() *fakeReportsRepository {
	return &fakeReportsRepository{
		settings: db.ShopSetting{
			Currency: "USD",
			Timezone: "Europe/Berlin",
			TaxRate:  "0.00000",
		},
		periodTotals: make(map[[2]int64]PeriodTotals),
		refundTotals: make(map[[2]int64]RefundTotals),
	}
}

func keyFor(start, end time.Time) [2]int64 { return [2]int64{start.Unix(), end.Unix()} }

func (f *fakeReportsRepository) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.settings, f.err
}

func (f *fakeReportsRepository) PeriodTotals(ctx context.Context, start, end time.Time) (db.PeriodTotalsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return db.PeriodTotalsRow{}, f.err
	}
	v := f.periodTotals[keyFor(start, end)]
	return db.PeriodTotalsRow{
		Gross: utils.FormatMoney(v.GrossSales), Refunds: utils.FormatMoney(v.Refunds),
		RefundCount: int32(v.RefundCount),
	}, nil
}

func (f *fakeReportsRepository) PeriodOrderCount(ctx context.Context, start, end time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return int64(f.periodTotals[keyFor(start, end)].OrderCount), nil
}

func (f *fakeReportsRepository) SalesTrend(ctx context.Context, tzName string, days int32) ([]db.SalesTrendRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := make([]db.SalesTrendRow, 0, len(f.trendRows))
	for _, row := range f.trendRows {
		out = append(out, db.SalesTrendRow{Day: row.Day, NetSales: utils.FormatMoney(row.NetSales), OrderCount: int32(row.OrderCount)})
	}
	return out, nil
}

func (f *fakeReportsRepository) TopItems(ctx context.Context, start, end time.Time, limit int32) ([]db.TopItemsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastTopStart, f.lastTopEnd = start, end
	f.lastTopLimit = limit
	out := make([]db.TopItemsRow, 0, len(f.topItems))
	for _, row := range f.topItems {
		out = append(out, db.TopItemsRow{ProductName: row.ProductName, Quantity: int32(row.Quantity), Revenue: utils.FormatMoney(row.Revenue)})
	}
	return out, nil
}

func (f *fakeReportsRepository) HourlyOrderCounts(ctx context.Context, start, end time.Time, tzName string) ([]db.HourlyOrderCountsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastHourStart, f.lastHourEnd = start, end
	f.lastHourTZ = tzName
	if f.err != nil {
		return nil, f.err
	}
	out := make([]db.HourlyOrderCountsRow, 0, len(f.hourRows))
	for _, row := range f.hourRows {
		out = append(out, db.HourlyOrderCountsRow{Hour: int32(row.Hour), OrderCount: int32(row.OrderCount)})
	}
	return out, nil
}

func (f *fakeReportsRepository) PaymentMethodTotals(ctx context.Context, start, end time.Time) ([]db.PaymentMethodTotalsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastSplitStart, f.lastSplitEnd = start, end
	out := make([]db.PaymentMethodTotalsRow, 0, len(f.splitRows))
	for _, row := range f.splitRows {
		out = append(out, db.PaymentMethodTotalsRow{Method: row.Method, Count: int32(row.Count), Amount: utils.FormatMoney(row.Amount)})
	}
	return out, nil
}

func (f *fakeReportsRepository) RefundTotals(ctx context.Context, start, end time.Time) (db.RefundTotalsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastRefundStart, f.lastRefundEnd = start, end
	if f.err != nil {
		return db.RefundTotalsRow{}, f.err
	}
	v := f.refundTotals[keyFor(start, end)]
	return db.RefundTotalsRow{Count: int32(v.Count), Total: utils.FormatMoney(v.Total)}, nil
}

func (f *fakeReportsRepository) RecentRefunds(ctx context.Context, limit int32) ([]db.RecentRefundsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]db.RecentRefundsRow, 0, len(f.recentRefunds))
	for _, row := range f.recentRefunds {
		out = append(out, db.RecentRefundsRow{
			OrderNumber: sql.NullInt64{Int64: row.OrderNumber, Valid: row.OrderNumber != 0},
			Amount:      utils.FormatMoney(row.Amount), CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

func principalWith(perms ...string) utils.Principal {
	return utils.NewPrincipal(1, []string{"admin"}, perms)
}

func principalNoPerms() utils.Principal {
	return utils.NewPrincipal(1, []string{"admin"}, []string{"order.read.all"})
}

func TestGetSalesSummaryAnonymous(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	_, err := svc.GetSalesSummary(context.Background())
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestGetSalesSummaryRequiresPermission(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	// order.read.all only → forbidden
	_, err := svc.GetSalesSummary(utils.WithPrincipal(context.Background(), principalNoPerms()))
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}

	// report.sales.read → success
	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	_, err = svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestNetSalesSubtractsRefunds(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	// todayStart in Berlin = Nov 3 00:00 Berlin = Nov 2 23:00 UTC
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	tomorrowStart := todayStart.Add(24 * time.Hour)
	// today window (Berlin tz): gross 10000¢, refunds 2500¢ ⇒ net 7500¢
	repo.periodTotals[keyFor(todayStart, tomorrowStart)] = PeriodTotals{
		GrossSales: 10000, Refunds: 2500, RefundCount: 1, OrderCount: 3,
	}
	// yesterday window unaffected by today's refunds
	yesterdayStart := todayStart.Add(-24 * time.Hour)
	yesterdayEnd := todayStart
	repo.periodTotals[keyFor(yesterdayStart, yesterdayEnd)] = PeriodTotals{
		GrossSales: 4000, Refunds: 0, RefundCount: 0, OrderCount: 2,
	}

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if summary.Today.NetSales != 7500 {
		t.Fatalf("today net sales = %d, want 7500", summary.Today.NetSales)
	}
	if summary.Today.GrossSales != 10000 {
		t.Fatalf("today gross sales = %d, want 10000", summary.Today.GrossSales)
	}
	if summary.Yesterday.NetSales != 4000 {
		t.Fatalf("yesterday net sales = %d, want 4000 (unaffected by today's refunds)", summary.Yesterday.NetSales)
	}
}

func TestAverageOrderValueHalfUp(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	tomorrow := todayStart.Add(24 * time.Hour)
	// net 350¢ ÷ 3 orders ⇒ 117¢ (half-up: 116.66→117)
	repo.periodTotals[keyFor(todayStart, tomorrow)] = PeriodTotals{
		GrossSales: 1000, Refunds: 650, RefundCount: 1, OrderCount: 3,
	}

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if summary.Today.AverageOrderValue != 117 {
		t.Fatalf("AOV = %d, want 117 (half-up of 350/3)", summary.Today.AverageOrderValue)
	}

	// zero orders ⇒ 0¢
	repo.periodTotals[keyFor(todayStart, tomorrow)] = PeriodTotals{
		GrossSales: 0, Refunds: 0, RefundCount: 0, OrderCount: 0,
	}
	summary, err = svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if summary.Today.AverageOrderValue != 0 {
		t.Fatalf("zero-order AOV = %d, want 0", summary.Today.AverageOrderValue)
	}
}

func TestTimezoneBucketingRespected(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.settings.Timezone = "Europe/Berlin"
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	// Payment at 2026-11-02T00:30+02:00 = 2026-11-01T22:30 UTC.
	// November Berlin is CET (UTC+1), so that's 2026-11-01T23:30 Berlin,
	// i.e. day 2026-11-01, NOT UTC day 2026-11-02.
	repo.trendRows = []DayPoint{
		{Day: "2026-11-01", NetSales: 5000, OrderCount: 2},
		{Day: "2026-11-02", NetSales: 0, OrderCount: 0},
		{Day: "2026-11-03", NetSales: 7000, OrderCount: 4},
		{Day: "2026-11-04", NetSales: 0, OrderCount: 0},
		{Day: "2026-11-05", NetSales: 0, OrderCount: 0},
		{Day: "2026-11-06", NetSales: 0, OrderCount: 0},
		{Day: "2026-11-07", NetSales: 0, OrderCount: 0},
	}

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if summary.Timezone != "Europe/Berlin" {
		t.Fatalf("timezone echoed = %q, want Europe/Berlin", summary.Timezone)
	}
	found := false
	for _, d := range summary.Trend {
		if d.Day == "2026-11-01" && d.NetSales == 5000 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected trend day 2026-11-01 with net 5000 (Berlin bucketing), got %+v", summary.Trend)
	}
	if len(summary.Trend) != 7 {
		t.Fatalf("trend rows = %d, want 7", len(summary.Trend))
	}
}

func TestHoursAllZeroFill(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	// no orders ⇒ Hours expands to 24 zero entries
	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if len(summary.Hours) != 24 {
		t.Fatalf("hours entries = %d, want 24", len(summary.Hours))
	}
	for i, h := range summary.Hours {
		if h.Hour != i || h.OrderCount != 0 {
			t.Fatalf("hour[%d] = %+v, want {Hour: %d, OrderCount: 0}", i, h, i)
		}
	}
}

func TestTopItemsPopulated(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.topItems = []TopItem{
		{ProductName: "Latte", Quantity: 10, Revenue: Money(4500)},
		{ProductName: "Cappuccino", Quantity: 5, Revenue: Money(2000)},
	}
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	wantStart7 := todayStart.AddDate(0, 0, -6)
	wantTomorrow := todayStart.AddDate(0, 0, 1)

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if len(summary.TopItems) != 2 {
		t.Fatalf("topItems = %d, want 2", len(summary.TopItems))
	}
	if summary.TopItems[0].ProductName != "Latte" || summary.TopItems[0].Quantity != 10 {
		t.Fatalf("topItems[0] = %+v, want Latte x10", summary.TopItems[0])
	}
	if summary.TopItems[1].ProductName != "Cappuccino" || summary.TopItems[1].Quantity != 5 {
		t.Fatalf("topItems[1] = %+v, want Cappuccino x5", summary.TopItems[1])
	}
	// pinned to the trailing-7-day window ending today, limit 5
	if !repo.lastTopStart.Equal(wantStart7) {
		t.Fatalf("topItems start = %v, want %v", repo.lastTopStart, wantStart7)
	}
	if !repo.lastTopEnd.Equal(wantTomorrow) {
		t.Fatalf("topItems end = %v, want %v", repo.lastTopEnd, wantTomorrow)
	}
	if repo.lastTopLimit != 5 {
		t.Fatalf("topItems limit = %d, want 5", repo.lastTopLimit)
	}
}

func TestHoursTrailingSevenDaysWindow(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.hourRows = []HourPoint{
		{Hour: 10, OrderCount: 4},
		{Hour: 11, OrderCount: 7},
	}
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	wantStart7 := todayStart.AddDate(0, 0, -6)
	wantTomorrow := todayStart.AddDate(0, 0, 1)

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if len(summary.Hours) != 24 {
		t.Fatalf("hours entries = %d, want 24", len(summary.Hours))
	}
	if summary.Hours[10].OrderCount != 4 || summary.Hours[11].OrderCount != 7 {
		t.Fatalf("hours not aggregated: %+v", summary.Hours)
	}
	for h := 0; h < 24; h++ {
		if summary.Hours[h].Hour != h {
			t.Fatalf("hours[%d].Hour = %d, want %d", h, summary.Hours[h].Hour, h)
		}
	}
	// pinned to the trailing-7-day window ending today, shop tz
	if !repo.lastHourStart.Equal(wantStart7) {
		t.Fatalf("hour start = %v, want %v", repo.lastHourStart, wantStart7)
	}
	if !repo.lastHourEnd.Equal(wantTomorrow) {
		t.Fatalf("hour end = %v, want %v", repo.lastHourEnd, wantTomorrow)
	}
	if repo.lastHourTZ != "Europe/Berlin" {
		t.Fatalf("hour tz = %q, want Europe/Berlin", repo.lastHourTZ)
	}
}

func TestAverageOrderValueSignAware(t *testing.T) {
	// positive half-up
	if got := averageOrderValue(Money(350), 3); got != 117 {
		t.Fatalf("averageOrderValue(350, 3) = %d, want 117", got)
	}
	// negative half-up, away from zero: -350/3 = -116.66 -> -117
	if got := averageOrderValue(Money(-350), 3); got != -117 {
		t.Fatalf("averageOrderValue(-350, 3) = %d, want -117", got)
	}
	// negative exact
	if got := averageOrderValue(Money(-351), 3); got != -117 {
		t.Fatalf("averageOrderValue(-351, 3) = %d, want -117", got)
	}
	// negative below half
	if got := averageOrderValue(Money(-349), 3); got != -116 {
		t.Fatalf("averageOrderValue(-349, 3) = %d, want -116", got)
	}
	// zero orders
	if got := averageOrderValue(0, 0); got != 0 {
		t.Fatalf("averageOrderValue(0, 0) = %d, want 0", got)
	}
}

func TestAverageOrderValueNegativeNetViaService(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	tomorrow := todayStart.Add(24 * time.Hour)
	// gross 1000¢, refunds 1500¢ recorded today ⇒ net -500¢ over 3 orders ⇒ -167¢ (sign-aware half-up)
	repo.periodTotals[keyFor(todayStart, tomorrow)] = PeriodTotals{
		GrossSales: 1000, Refunds: 1500, RefundCount: 2, OrderCount: 3,
	}

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	summary, err := svc.GetSalesSummary(ctx)
	if err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	if summary.Today.NetSales != -500 {
		t.Fatalf("today net sales = %d, want -500", summary.Today.NetSales)
	}
	if summary.Today.AverageOrderValue != -167 {
		t.Fatalf("today AOV = %d, want -167 (sign-aware half-up of -500/3)", summary.Today.AverageOrderValue)
	}
}

func TestThirtyDayCalendarWindow(t *testing.T) {
	repo := newFakeReportsRepository()
	svc := NewReportService(repo, nil)

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	todayStart := time.Date(2026, 11, 3, 0, 0, 0, 0, berlin)
	wantStart30 := todayStart.AddDate(0, 0, -29)
	wantTomorrow := todayStart.AddDate(0, 0, 1)

	ctx := utils.WithPrincipal(context.Background(), principalWith("report.sales.read"))
	if _, err := svc.GetSalesSummary(ctx); err != nil {
		t.Fatalf("GetSalesSummary: %v", err)
	}
	// refunds and payment split both span the trailing 30 calendar days ending today
	if !repo.lastRefundStart.Equal(wantStart30) || !repo.lastRefundEnd.Equal(wantTomorrow) {
		t.Fatalf("refund window = [%v, %v), want [%v, %v)",
			repo.lastRefundStart, repo.lastRefundEnd, wantStart30, wantTomorrow)
	}
	if !repo.lastSplitStart.Equal(wantStart30) || !repo.lastSplitEnd.Equal(wantTomorrow) {
		t.Fatalf("split window = [%v, %v), want [%v, %v)",
			repo.lastSplitStart, repo.lastSplitEnd, wantStart30, wantTomorrow)
	}
}

// --- ReportsRepository methods added for ranged and dashboard reports ---

func (f *fakeReportsRepository) PeriodDiscounts(ctx context.Context, start, end time.Time) (string, error) {
	return "0.00", nil
}

func (f *fakeReportsRepository) SalesTrendRange(ctx context.Context, start, end time.Time, timezone string) ([]db.SalesTrendRangeRow, error) {
	return nil, nil
}

func (f *fakeReportsRepository) OrderCountsByStatus(ctx context.Context, start, end time.Time) ([]db.OrderCountsByStatusRow, error) {
	return nil, nil
}

func (f *fakeReportsRepository) OpenOrderCount(ctx context.Context) (int32, error) { return 0, nil }

func (f *fakeReportsRepository) RecentOrders(ctx context.Context, limit int32) ([]db.Order, error) {
	return nil, nil
}

func (f *fakeReportsRepository) PreparationQueueCount(ctx context.Context) (int32, error) {
	return 0, nil
}

func (f *fakeReportsRepository) OldestWaitingOrder(ctx context.Context) (db.Order, error) {
	return db.Order{}, repository.ErrNotFound
}

func (f *fakeReportsRepository) ExpenseTotal(ctx context.Context, start, end time.Time) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastExpenseStart, f.lastExpenseEnd = start, end
	if f.expenseTotal == "" {
		return "0.00", nil
	}
	return f.expenseTotal, nil
}

func (f *fakeReportsRepository) PurchaseCostTotal(ctx context.Context, start, end time.Time) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.purchaseTotal == "" {
		return "0.00", nil
	}
	return f.purchaseTotal, nil
}

func (f *fakeReportsRepository) ProductConsumption(ctx context.Context, start, end time.Time) ([]db.ProductConsumptionRow, error) {
	return f.consumptionRows, nil
}

func (f *fakeReportsRepository) StockMovementsInRange(ctx context.Context, start, end time.Time, limit int32) ([]db.StockMovement, error) {
	return f.movements, nil
}

func TestLocalDateUsesShopTimezone(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Phnom_Penh")
	if err != nil {
		t.Skipf("timezone data unavailable: %v", err)
	}
	// 2026-12-17T18:00Z is 2026-12-18 01:00 in Phnom Penh (+07).
	instant := time.Date(2026, 12, 17, 18, 0, 0, 0, time.UTC)
	got := localDate(instant, loc)
	want := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("localDate = %s, want %s", got, want)
	}
}

func TestShopLocationFallsBackToUTC(t *testing.T) {
	for _, name := range []string{"", "Not/AZone"} {
		loc, err := shopLocation(name)
		if err != nil {
			t.Fatalf("shopLocation(%q): %v", name, err)
		}
		if loc != time.UTC {
			t.Errorf("shopLocation(%q) = %s, want UTC", name, loc)
		}
	}
}

// Covers BR-RPT-03: profit = net sales - expenses - purchase costs.
func TestProfitIsNetSalesMinusExpensesAndPurchases(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000"}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	repo.periodTotals[keyFor(start, end)] = PeriodTotals{GrossSales: 10000, Refunds: 1000, OrderCount: 4}
	repo.expenseTotal = "20.00"
	repo.purchaseTotal = "5.00"
	svc := NewReportService(repo, nil)
	report, err := svc.FinancialReport(adminPrincipal(), start, end)
	if err != nil {
		t.Fatalf("FinancialReport: %v", err)
	}
	if report.NetSales != 9000 {
		t.Errorf("net sales = %d, want 9000", report.NetSales)
	}
	if report.Profit != 6500 {
		t.Errorf("profit = %d, want 6500", report.Profit)
	}
}

// Covers BR-RPT-06: admin full, cashier today only, barista and customer none.
func TestCashiersAreLimitedToTodaysReports(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000"}
	svc := NewReportService(repo, nil)
	cashier := ctxWithPrincipal(principal(1, []string{"cashier"}, []string{"report.sales.read"}))
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Truncate(time.Hour)
	if _, err := svc.SalesReport(cashier, yesterday.Add(-time.Hour), yesterday); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier past range: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.SalesReport(adminPrincipal(), yesterday.Add(-time.Hour), yesterday); err != nil {
		t.Errorf("admin past range: %v", err)
	}
	customer := ctxWithPrincipal(principal(2, []string{"customer"}, nil))
	if _, err := svc.SalesReport(customer, yesterday, yesterday.Add(time.Hour)); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer: expected ErrForbidden, got %v", err)
	}
}

// Covers BR-RPT-07: inventory reports read stock movements.
func TestInventoryReportReadsStockMovements(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.movements = []db.StockMovement{{ID: 1, InventoryItemID: 1, QuantityDelta: "-1.000", Reason: "sale"}}
	svc := NewReportService(repo, newFakeInventoryRepository())
	report, err := svc.InventoryReport(adminPrincipal(), time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("InventoryReport: %v", err)
	}
	if len(report.Movements) != 1 || report.Movements[0].Reason != "sale" {
		t.Errorf("movements = %+v, want the repository movement", report.Movements)
	}
}

// parseCSV parses an export back with encoding/csv; a malformed export
// (e.g. backslash-escaped quotes) fails to round-trip its fields.
func parseCSV(t *testing.T, out string) [][]string {
	t.Helper()
	// Sections have different column counts, so don't pin FieldsPerRecord.
	r := csv.NewReader(strings.NewReader(out))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("CSV export does not parse: %v\n--- export ---\n%s", err, out)
	}
	return records
}

func containsRecord(records [][]string, want []string) bool {
	for _, record := range records {
		if len(record) == len(want) {
			match := true
			for i := range want {
				if record[i] != want[i] {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
	}
	return false
}

// Covers FR-RPT-05: CSV exports escape quotes by doubling them (CSV rules),
// not with backslashes as fmt %q does.
func TestSalesReportCSVDoublesQuotes(t *testing.T) {
	repo := newFakeReportsRepository()
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	repo.periodTotals[keyFor(start, end)] = PeriodTotals{GrossSales: 10000, Refunds: 1000, OrderCount: 4}
	repo.topItems = []TopItem{{ProductName: `Mocha "Special", Large`, Quantity: 2, Revenue: Money(1000)}}
	svc := NewReportService(repo, nil)

	got, err := svc.ExportSalesReportCSV(adminPrincipal(), start, end)
	if err != nil {
		t.Fatalf("ExportSalesReportCSV: %v", err)
	}
	if strings.Contains(got, `\"`) {
		t.Errorf("export uses backslash-escaped quotes:\n%s", got)
	}
	if !strings.Contains(got, `"Mocha ""Special"", Large"`) {
		t.Errorf("product name not CSV-escaped with doubled quotes:\n%s", got)
	}
	// Plain fields need no quoting.
	if !strings.Contains(got, "currency,USD\n") {
		t.Errorf("expected unquoted metric row currency,USD:\n%s", got)
	}
	records := parseCSV(t, got)
	if !containsRecord(records, []string{`Mocha "Special", Large`, "2", "10.00"}) {
		t.Errorf("parsed records missing product row; got %+v", records)
	}
}

// Covers FR-RPT-05: CSV exports escape quotes, commas and newlines in
// inventory names, movement reasons/notes and consumption lines.
func TestInventoryReportCSVDoublesQuotes(t *testing.T) {
	repo := newFakeReportsRepository()
	invRepo := newFakeInventoryRepository()
	invRepo.items[1] = db.InventoryItem{
		ID: 1, Name: `Beans, "Dark" Roast`, Unit: "kg",
		Quantity: "1.000", LowStockThreshold: "5.000",
	}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	repo.movements = []db.StockMovement{{
		ID: 1, InventoryItemID: 1, QuantityDelta: "-1.000",
		Reason:    `manual "adjust", restock`,
		Note:      "first line\nsecond \"quoted\" line",
		CreatedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}}
	repo.consumptionRows = []db.ProductConsumptionRow{{
		ProductName: `Mocha "Special"`, InventoryItemName: `Beans, "Dark" Roast`,
		Unit: "kg", Quantity: "0.100",
	}}
	svc := NewReportService(repo, invRepo)

	got, err := svc.ExportInventoryReportCSV(adminPrincipal(), start, end)
	if err != nil {
		t.Fatalf("ExportInventoryReportCSV: %v", err)
	}
	if strings.Contains(got, `\"`) {
		t.Errorf("export uses backslash-escaped quotes:\n%s", got)
	}
	if !strings.Contains(got, `"Beans, ""Dark"" Roast"`) {
		t.Errorf("item name not CSV-escaped with doubled quotes:\n%s", got)
	}
	records := parseCSV(t, got)
	want := [][]string{
		{"true", `Beans, "Dark" Roast`, "kg", "1.000", "5.000"},
		{"false", `Beans, "Dark" Roast`, "kg", "1.000", "5.000"},
		{"movement", "1", `manual "adjust", restock`, "-1.000", "first line\nsecond \"quoted\" line", "2026-12-02T10:00:00Z"},
		{"consumption", `Mocha "Special"`, `Beans, "Dark" Roast`, "kg", "0.100"},
	}
	for _, row := range want {
		if !containsRecord(records, row) {
			t.Errorf("parsed records missing %q; got %+v", row, records)
		}
	}
}

// Covers FR-RPT-05: financial CSV exports are plain CSV via a CSV writer.
func TestFinancialReportCSV(t *testing.T) {
	repo := newFakeReportsRepository()
	repo.settings = db.ShopSetting{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000"}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	repo.periodTotals[keyFor(start, end)] = PeriodTotals{GrossSales: 10000, Refunds: 1000, OrderCount: 4}
	repo.expenseTotal = "20.00"
	repo.purchaseTotal = "5.00"
	svc := NewReportService(repo, nil)

	got, err := svc.ExportFinancialReportCSV(adminPrincipal(), start, end)
	if err != nil {
		t.Fatalf("ExportFinancialReportCSV: %v", err)
	}
	if !strings.Contains(got, "currency,USD\n") {
		t.Errorf("expected unquoted metric row currency,USD:\n%s", got)
	}
	records := parseCSV(t, got)
	if !containsRecord(records, []string{"profit", "65.00"}) {
		t.Errorf("parsed records missing profit row; got %+v", records)
	}
}
