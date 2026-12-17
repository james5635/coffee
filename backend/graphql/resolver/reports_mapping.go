package resolver

import (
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
		OrderNumber: graphID(r.OrderNumber),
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
