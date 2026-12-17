package resolver

import (
	"testing"

	"github.com/james5635/coffee/backend/db"
)

func TestGraphPaymentWithReceiptFields(t *testing.T) {
	cashier := "Cass Cashier"
	payment := db.Payment{
		ID: 7, Kind: "payment", Status: "succeeded", Method: "cash", Amount: "5.00",
	}
	mapped := graphPaymentWith(payment, "1042", &cashier)
	if mapped.OrderNumber != "1042" {
		t.Errorf("order number = %q, want 1042", mapped.OrderNumber)
	}
	if mapped.CashierName == nil || *mapped.CashierName != cashier {
		t.Errorf("cashier = %v, want %q", mapped.CashierName, cashier)
	}
	if mapped.ID != graphID(7) || mapped.Method != "CASH" {
		t.Errorf("base fields = %+v", mapped)
	}
}
