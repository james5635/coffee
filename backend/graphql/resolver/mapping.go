package resolver

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
)

func graphID(id int64) string { return strconv.FormatInt(id, 10) }

func parseGraphID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%w: invalid ID", service.ErrInvalidInput)
	}
	return id, nil
}

func parseGraphMoney(value string) (service.Money, error) {
	money, err := utils.ParseMoney(value)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid amount", service.ErrInvalidInput)
	}
	return money, nil
}

// graphMoney normalizes a decimal string from the database to two decimals.
func graphMoney(value string) string {
	money, err := utils.ParseMoney(value)
	if err != nil {
		return value
	}
	return utils.FormatMoney(money)
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	copied := value.String
	return &copied
}

func nullableID(value sql.NullInt64) *string {
	if !value.Valid {
		return nil
	}
	id := graphID(value.Int64)
	return &id
}

func nullableTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	copied := value.Time
	return &copied
}

func graphCategory(category db.Category) *model.Category {
	return &model.Category{
		ID: graphID(category.ID), Name: category.Name,
		Description: category.Description, SortOrder: category.SortOrder,
	}
}

func graphProduct(product service.ProductView) *model.Product {
	result := &model.Product{
		ID: graphID(product.ID), CategoryID: nullableID(product.CategoryID),
		Name: product.Name, Description: product.Description,
		Price: graphMoney(product.Price), Sku: nullableString(product.Sku),
		ImageURL:       product.ImageUrl,
		ModifierGroups: make([]*model.ModifierGroup, 0, len(product.Groups)),
	}
	for _, group := range product.Groups {
		mappedGroup := &model.ModifierGroup{
			ID: graphID(group.ID), Name: group.Name, MinSelections: group.MinSelections,
			MaxSelections: group.MaxSelections, IsRequired: group.IsRequired,
			SortOrder: group.SortOrder, Modifiers: make([]*model.Modifier, 0, len(group.Options)),
		}
		for _, modifier := range group.Options {
			mappedGroup.Modifiers = append(mappedGroup.Modifiers, &model.Modifier{
				ID: graphID(modifier.ID), Name: modifier.Name,
				PriceDelta: graphMoney(modifier.PriceDelta), SortOrder: modifier.SortOrder,
			})
		}
		result.ModifierGroups = append(result.ModifierGroups, mappedGroup)
	}
	return result
}

func graphOrder(order service.OrderView) *model.Order {
	result := &model.Order{
		ID: graphID(order.ID), OrderNumber: graphID(order.OrderNumber.Int64),
		Status:       model.OrderStatus(strings.ToUpper(order.Status)),
		OrderType:    model.OrderType(strings.ToUpper(order.OrderType)),
		CustomerName: nullableString(order.CustomerName), CustomerEmail: nullableString(order.CustomerEmail),
		Notes:          order.Notes,
		Subtotal:       graphMoney(order.Subtotal),
		DiscountAmount: graphMoney(order.DiscountAmount),
		TaxAmount:      graphMoney(order.TaxAmount),
		Total:          graphMoney(order.Total), Currency: order.Currency,
		CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt,
		CompletedAt: nullableTime(order.CompletedAt), Items: make([]*model.OrderItem, 0, len(order.Items)),
		Payments: make([]*model.Payment, 0, len(order.Payments)),
	}
	for _, item := range order.Items {
		mappedItem := &model.OrderItem{
			ID: graphID(item.ID), ProductID: nullableID(item.ProductID),
			ProductName: item.ProductName, Quantity: item.Quantity,
			UnitPrice: graphMoney(item.UnitPrice), LineTotal: graphMoney(item.LineTotal),
			SpecialInstructions: item.SpecialInstructions,
			Modifiers:           make([]*model.OrderItemModifier, 0, len(item.Modifiers)),
		}
		for _, modifier := range item.Modifiers {
			mappedItem.Modifiers = append(mappedItem.Modifiers, &model.OrderItemModifier{
				ID: graphID(modifier.ID), ModifierID: nullableID(modifier.ModifierID),
				ModifierName: modifier.ModifierName, PriceDelta: graphMoney(modifier.PriceDelta),
			})
		}
		result.Items = append(result.Items, mappedItem)
	}
	for _, payment := range order.Payments {
		result.Payments = append(result.Payments, graphPayment(payment))
	}
	return result
}

func graphPayment(payment db.Payment) *model.Payment {
	return &model.Payment{
		ID:                graphID(payment.ID),
		Kind:              model.PaymentKind(strings.ToUpper(payment.Kind)),
		Status:            model.PaymentStatus(strings.ToUpper(payment.Status)),
		Method:            model.PaymentMethod(strings.ToUpper(payment.Method)),
		Amount:            graphMoney(payment.Amount),
		ExternalReference: nullableString(payment.ExternalReference),
		CreatedAt:         payment.CreatedAt,
		SettledAt:         nullableTime(payment.SettledAt),
	}
}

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
func viewer(v service.Viewer) *model.Viewer {
	roles := v.Roles
	if roles == nil {
		roles = []string{}
	}
	return &model.Viewer{
		ID:          graphID(v.ID),
		Email:       v.Email,
		DisplayName: v.DisplayName,
		Roles:       roles,
	}
}

// authPayload maps a service TokenPair to the GraphQL AuthPayload.
func authPayload(pair service.TokenPair) *model.AuthPayload {
	return &model.AuthPayload{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int32(pair.ExpiresIn),
	}
}
