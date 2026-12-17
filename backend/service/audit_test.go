package service

import (
	"errors"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// Covers BR-AUD-01: privileged mutations write their audit entry with the
// mutation (the repository fake records the audit passed in the same call).
func TestPrivilegedMutationsAreAudited(t *testing.T) {
	repo := &fakeSettingsRepository{exists: true, settings: db.ShopSetting{ID: 1, Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0.00000", PaymentMethods: "cash"}}
	svc := NewSettingsService(repo)
	if _, err := svc.Update(adminPrincipal(), ShopSettingsInput{
		Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0", PaymentMethods: []string{"cash"},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if repo.lastAudit.Entity != "settings" || !repo.lastAudit.ActorID.Valid {
		t.Errorf("audit = %+v, want a settings entry with an actor", repo.lastAudit)
	}
}

// Covers BR-AUD-02: audit entries are readable by admin only.
func TestAuditLogsAreAdminOnly(t *testing.T) {
	svc := NewAuditService(&fakeAuditRepository{})
	customer := ctxWithPrincipal(principal(1, []string{"customer"}, nil))
	if _, err := svc.List(customer, repository.AuditFilter{}); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.List(adminPrincipal(), repository.AuditFilter{}); err != nil {
		t.Errorf("admin: %v", err)
	}
}
