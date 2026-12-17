package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
	"strings"
)

func graphSalesSnapshot(s service.SalesSnapshot) *model.SalesSnapshot {
	return &model.SalesSnapshot{
		NetSales:          utils.FormatMoney(s.NetSales),
		GrossSales:        utils.FormatMoney(s.GrossSales),
		OrderCount:        int32(s.OrderCount),
		AverageOrderValue: utils.FormatMoney(s.AverageOrderValue),
		RefundCount:       int32(s.RefundCount),
		RefundTotal:       utils.FormatMoney(s.RefundTotal),
	}
}

func graphDayPoint(p service.DayPoint) *model.DayPoint {
	return &model.DayPoint{
		Day:        p.Day,
		NetSales:   utils.FormatMoney(p.NetSales),
		OrderCount: int32(p.OrderCount),
	}
}

func graphTopItem(i service.TopItem) *model.TopItem {
	return &model.TopItem{
		ProductName: i.ProductName,
		Quantity:    int32(i.Quantity),
		Revenue:     utils.FormatMoney(i.Revenue),
	}
}

func graphHourPoint(h service.HourPoint) *model.HourPoint {
	return &model.HourPoint{
		Hour:       int32(h.Hour),
		OrderCount: int32(h.OrderCount),
	}
}

func graphPaymentMethodPoint(p service.PaymentMethodPoint) *model.PaymentMethodPoint {
	return &model.PaymentMethodPoint{
		Method: model.PaymentMethod(strings.ToUpper(p.Method)),
		Count:  int32(p.Count),
		Amount: utils.FormatMoney(p.Amount),
	}
}

func graphRefundLine(r service.RefundLine) *model.RefundLine {
	return &model.RefundLine{
		OrderNumber: orderNumber(r.OrderNumber),
		Amount:      utils.FormatMoney(r.Amount),
		CreatedAt:   r.CreatedAt,
	}
}

func graphRefundSummary(r service.RefundTotals, recent []service.RefundLine) *model.RefundSummary {
	recentLines := make([]*model.RefundLine, 0, len(recent))
	for _, l := range recent {
		recentLines = append(recentLines, graphRefundLine(l))
	}
	return &model.RefundSummary{
		Count:  int32(r.Count),
		Total:  utils.FormatMoney(r.Total),
		Recent: recentLines,
	}
}

// graphSalesSummary maps a service.SalesSummary to the GraphQL SalesSummary.

func graphSalesSummary(s service.SalesSummary) *model.SalesSummary {
	today := graphSalesSnapshot(s.Today)
	yesterday := graphSalesSnapshot(s.Yesterday)
	trend := make([]*model.DayPoint, 0, len(s.Trend))
	for _, p := range s.Trend {
		trend = append(trend, graphDayPoint(p))
	}
	topItems := make([]*model.TopItem, 0, len(s.TopItems))
	for _, i := range s.TopItems {
		topItems = append(topItems, graphTopItem(i))
	}
	hours := make([]*model.HourPoint, 0, len(s.Hours))
	for _, h := range s.Hours {
		hours = append(hours, graphHourPoint(h))
	}
	split := make([]*model.PaymentMethodPoint, 0, len(s.Split))
	for _, p := range s.Split {
		split = append(split, graphPaymentMethodPoint(p))
	}
	return &model.SalesSummary{
		Currency: s.Currency, Timezone: s.Timezone,
		Today: today, Yesterday: yesterday,
		Trend: trend, TopItems: topItems, Hours: hours, Split: split,
		Refunds: graphRefundSummary(s.Refunds, s.RecentRefunds),
	}
}

// viewer maps a service Viewer to the GraphQL Viewer.

func graphAuditLog(entry db.AuditLog) *model.AuditLog {
	return &model.AuditLog{
		ID: graphID(entry.ID), ActorID: nullableID(entry.ActorID),
		Action: entry.Action, Entity: entry.Entity, EntityID: nullableID(entry.EntityID),
		BeforeSummary: entry.BeforeSummary, AfterSummary: entry.AfterSummary,
		CreatedAt: entry.CreatedAt,
	}
}

func splitMethods(value string) []string {
	parts := strings.Split(value, ",")
	methods := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			methods = append(methods, trimmed)
		}
	}
	return methods
}

func graphShopSettings(settings db.ShopSetting) *model.ShopSettings {
	return &model.ShopSettings{
		Name: settings.Name, Currency: settings.Currency, Timezone: settings.Timezone,
		TaxRate: settings.TaxRate, ReceiptFooter: settings.ReceiptFooter,
		PaymentMethods: splitMethods(settings.PaymentMethods),
	}
}

func graphOrderFromRow(order db.Order) *model.Order {
	return graphOrder(service.OrderView{Order: order})
}

func graphDashboard(d service.Dashboard) *model.Dashboard {
	result := &model.Dashboard{
		Role:          d.Role,
		Today:         graphSalesSnapshot(d.Today),
		OrderCounts:   make([]*model.StatusCount, 0, len(d.OrderCounts)),
		LowStock:      make([]*model.InventoryItem, 0, len(d.LowStock)),
		RefundsToday:  graphRefundSummary(d.RefundsToday, nil),
		ExpensesToday: utils.FormatMoney(d.ExpensesToday),
		RecentOrders:  make([]*model.Order, 0, len(d.RecentOrders)),
		OpenOrders:    int32(d.OpenOrders),
		QueueSize:     int32(d.QueueSize),
		Split:         make([]*model.PaymentMethodPoint, 0, len(d.Split)),
	}
	for _, point := range d.Split {
		result.Split = append(result.Split, graphPaymentMethodPoint(point))
	}
	for _, count := range d.OrderCounts {
		result.OrderCounts = append(result.OrderCounts, &model.StatusCount{
			Status: model.OrderStatus(strings.ToUpper(count.Status)), Count: int32(count.Count),
		})
	}
	for _, item := range d.LowStock {
		result.LowStock = append(result.LowStock, graphLowStockRow(item))
	}
	for _, order := range d.RecentOrders {
		result.RecentOrders = append(result.RecentOrders, graphOrderFromRow(order))
	}
	if d.OldestWaitingOrder != nil {
		result.OldestWaitingOrder = graphOrderFromRow(*d.OldestWaitingOrder)
	}
	return result
}

func graphSalesReport(report service.SalesReport) *model.SalesReport {
	topItems := make([]*model.TopItem, 0, len(report.TopItems))
	for _, item := range report.TopItems {
		topItems = append(topItems, graphTopItem(item))
	}
	split := make([]*model.PaymentMethodPoint, 0, len(report.Split))
	for _, point := range report.Split {
		split = append(split, graphPaymentMethodPoint(point))
	}
	trend := make([]*model.DayPoint, 0, len(report.Trend))
	for _, point := range report.Trend {
		trend = append(trend, graphDayPoint(point))
	}
	return &model.SalesReport{
		Currency: report.Currency, Timezone: report.Timezone, Start: report.Start, End: report.End,
		GrossSales: utils.FormatMoney(report.GrossSales), Refunds: utils.FormatMoney(report.Refunds),
		NetSales: utils.FormatMoney(report.NetSales), Discounts: utils.FormatMoney(report.Discounts),
		OrderCount: int32(report.OrderCount), AverageOrderValue: utils.FormatMoney(report.AverageOrderValue),
		TopItems: topItems, Split: split, Trend: trend,
	}
}

func graphInventoryReport(report service.InventoryReport) *model.InventoryReport {
	result := &model.InventoryReport{
		LowStock:    make([]*model.InventoryItem, 0, len(report.LowStock)),
		Stock:       make([]*model.InventoryItem, 0, len(report.Stock)),
		Movements:   make([]*model.StockMovement, 0, len(report.Movements)),
		Consumption: make([]*model.ConsumptionLine, 0, len(report.Consumption)),
	}
	for _, item := range report.LowStock {
		result.LowStock = append(result.LowStock, graphLowStockRow(item))
	}
	for _, item := range report.Stock {
		result.Stock = append(result.Stock, graphInventoryItemRow(item))
	}
	for _, movement := range report.Movements {
		result.Movements = append(result.Movements, graphStockMovement(movement))
	}
	for _, line := range report.Consumption {
		result.Consumption = append(result.Consumption, &model.ConsumptionLine{
			ProductName: line.ProductName, InventoryItemName: line.InventoryItemName,
			Unit: line.Unit, Quantity: line.Quantity,
		})
	}
	return result
}

func graphFinancialReport(report service.FinancialReport) *model.FinancialReport {
	return &model.FinancialReport{
		Currency: report.Currency, Start: report.Start, End: report.End,
		Revenue: utils.FormatMoney(report.Revenue), Refunds: utils.FormatMoney(report.Refunds),
		NetSales: utils.FormatMoney(report.NetSales), Expenses: utils.FormatMoney(report.Expenses),
		PurchaseCosts: utils.FormatMoney(report.PurchaseCosts), Profit: utils.FormatMoney(report.Profit),
	}
}
