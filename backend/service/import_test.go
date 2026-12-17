package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/utils"
)

var testRows = []db.ListProductsOrderedRow{
	{ID: 1, Name: "Espresso", Price: "2.50"},
	{ID: 2, Name: "Cappuccino", Price: "3.75"},
	{ID: 3, Name: "Black Tea", Price: "2.75"},
	{ID: 4, Name: "Butter Croissant", Price: "3.25"},
}

func fixedNow() time.Time {
	return time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
}

func TestBuildReportPlanDeterministic(t *testing.T) {
	first, err := buildReportPlan(fixedNow(), testRows)
	if err != nil {
		t.Fatalf("buildReportPlan: %v", err)
	}
	second, err := buildReportPlan(fixedNow(), testRows)
	if err != nil {
		t.Fatalf("buildReportPlan: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("plan is not deterministic")
	}
}

func TestBuildReportPlanShape(t *testing.T) {
	plan, err := buildReportPlan(fixedNow(), testRows)
	if err != nil {
		t.Fatalf("buildReportPlan: %v", err)
	}
	if len(plan.Orders) != demoDays*3 {
		t.Fatalf("orders = %d, want %d", len(plan.Orders), demoDays*3)
	}

	cancelled, failed, pending, succeeded := 0, 0, 0, 0
	for _, order := range plan.Orders {
		if order.Status == "cancelled" {
			cancelled++
			if order.PaymentStatus != "" {
				t.Errorf("cancelled order %v got a payment", order.CreatedAt)
			}
		}
		switch order.PaymentStatus {
		case "failed":
			failed++
		case "pending":
			pending++
		case "succeeded":
			succeeded++
		}
	}
	if cancelled != 5 {
		t.Errorf("cancelled = %d, want 5", cancelled)
	}
	if failed != 1 || pending != 1 {
		t.Errorf("failed/pending payments = %d/%d, want 1/1", failed, pending)
	}
	if succeeded != len(plan.Orders)-cancelled-failed-pending {
		t.Errorf("succeeded = %d", succeeded)
	}
	if len(plan.Refunds) != 3 {
		t.Errorf("refunds = %d, want 3", len(plan.Refunds))
	}
}

func TestBuildReportPlanTotalsAndItems(t *testing.T) {
	plan, err := buildReportPlan(fixedNow(), testRows)
	if err != nil {
		t.Fatalf("buildReportPlan: %v", err)
	}
	for _, order := range plan.Orders {
		wantItems := 1
		switch order.CreatedAt.Hour() {
		case 12:
			wantItems = 2
		case 18:
			wantItems = 3
		}
		if len(order.Items) != wantItems {
			t.Errorf("order %v has %d items, want %d", order.CreatedAt, len(order.Items), wantItems)
		}
		var sum utils.Money
		for _, item := range order.Items {
			line, err := utils.ParseMoney(item.LineTotal)
			if err != nil {
				t.Fatalf("line total %q: %v", item.LineTotal, err)
			}
			sum += line
			if item.Quantity != 1 && item.Quantity != 2 {
				t.Errorf("quantity = %d", item.Quantity)
			}
		}
		if order.Total != utils.FormatMoney(sum) {
			t.Errorf("order total = %q, want %q", order.Total, utils.FormatMoney(sum))
		}
	}
}

func TestBuildReportPlanRequiresProducts(t *testing.T) {
	if _, err := buildReportPlan(fixedNow(), nil); err == nil {
		t.Fatalf("expected an error without products")
	}
}
