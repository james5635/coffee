package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakeSettingsRepository is an in-memory SettingsRepository.
type fakeSettingsRepository struct {
	settings db.ShopSetting
	exists   bool
}

func (f *fakeSettingsRepository) GetShopSettings(ctx context.Context) (db.ShopSetting, error) {
	if !f.exists {
		return db.ShopSetting{}, repository.ErrNotFound
	}
	return f.settings, nil
}

func (f *fakeSettingsRepository) UpdateShopSettings(ctx context.Context, params db.UpdateShopSettingsParams) (db.ShopSetting, error) {
	f.settings = db.ShopSetting{
		ID: 1, Name: params.Name, Currency: params.Currency, Timezone: params.Timezone,
		TaxRate: params.TaxRate, ReceiptFooter: params.ReceiptFooter,
		PaymentMethods: params.PaymentMethods,
	}
	f.exists = true
	return f.settings, nil
}

func (f *fakeSettingsRepository) EnsureShopSettings(ctx context.Context, params db.EnsureShopSettingsParams) error {
	if f.exists {
		return nil
	}
	f.settings = db.ShopSetting{
		ID: 1, Name: params.Name, Currency: params.Currency, Timezone: params.Timezone,
		TaxRate: params.TaxRate, PaymentMethods: "cash,qr",
	}
	f.exists = true
	return nil
}

// fakeAuditRepository records audit entries.
type fakeAuditRepository struct {
	entries []db.CreateAuditLogParams
}

func (f *fakeAuditRepository) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	f.entries = append(f.entries, params)
	return db.AuditLog{ID: int64(len(f.entries))}, nil
}

func (f *fakeAuditRepository) ListAuditLogs(ctx context.Context, filter repository.AuditFilter) ([]db.AuditLog, error) {
	return nil, nil
}

func newSettingsService(t *testing.T, repo *fakeSettingsRepository, audit *fakeAuditRepository) *settingsService {
	t.Helper()
	return &settingsService{repository: repo, audit: audit}
}

func adminContext() context.Context {
	return ctxWithPrincipal(principal(1, []string{"admin"}, []string{"settings.read", "settings.manage"}))
}

func TestSettingsUpdateValidatesConfiguration(t *testing.T) {
	repo := &fakeSettingsRepository{}
	audit := &fakeAuditRepository{}
	svc := newSettingsService(t, repo, audit)

	updated, err := svc.Update(adminContext(), ShopSettingsInput{
		Name: "Koffchak", Currency: "usd", Timezone: "Asia/Phnom_Penh", TaxRate: "0.05",
		ReceiptFooter: "Thanks!", PaymentMethods: []string{"cash", "qr"},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Currency != "USD" || updated.TaxRate != "0.05000" {
		t.Errorf("currency/tax = %q/%q, want USD/0.05000", updated.Currency, updated.TaxRate)
	}
	if len(audit.entries) != 1 || audit.entries[0].Entity != "settings" {
		t.Errorf("audit entries = %+v, want one settings entry", audit.entries)
	}
}

func TestSettingsUpdateRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name  string
		input ShopSettingsInput
	}{
		{"blank name", ShopSettingsInput{Name: "", Currency: "USD", Timezone: "UTC", TaxRate: "0", PaymentMethods: []string{"cash"}}},
		{"bad currency", ShopSettingsInput{Name: "Shop", Currency: "US", Timezone: "UTC", TaxRate: "0", PaymentMethods: []string{"cash"}}},
		{"bad timezone", ShopSettingsInput{Name: "Shop", Currency: "USD", Timezone: "Mars/Olympus", TaxRate: "0", PaymentMethods: []string{"cash"}}},
		{"tax over one", ShopSettingsInput{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "1.5", PaymentMethods: []string{"cash"}}},
		{"unknown method", ShopSettingsInput{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0", PaymentMethods: []string{"bitcoin"}}},
		{"no method", ShopSettingsInput{Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0", PaymentMethods: nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newSettingsService(t, &fakeSettingsRepository{}, &fakeAuditRepository{})
			if _, err := svc.Update(adminContext(), tc.input); !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestSettingsUpdateRequiresAdmin(t *testing.T) {
	svc := newSettingsService(t, &fakeSettingsRepository{}, &fakeAuditRepository{})
	cashier := ctxWithPrincipal(principal(2, []string{"cashier"}, []string{"settings.read"}))
	if _, err := svc.Update(cashier, ShopSettingsInput{
		Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0", PaymentMethods: []string{"cash"},
	}); !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestSettingsGetRequiresReadPermission(t *testing.T) {
	repo := &fakeSettingsRepository{exists: true, settings: db.ShopSetting{ID: 1, Name: "Shop"}}
	svc := newSettingsService(t, repo, &fakeAuditRepository{})
	if _, err := svc.Get(context.Background()); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("anonymous: expected ErrUnauthenticated, got %v", err)
	}
	customer := ctxWithPrincipal(principal(9, []string{"customer"}, nil))
	if _, err := svc.Get(customer); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer: expected ErrForbidden, got %v", err)
	}
	staff := ctxWithPrincipal(principal(2, []string{"barista"}, []string{"settings.read"}))
	if _, err := svc.Get(staff); err != nil {
		t.Errorf("staff: unexpected error %v", err)
	}
}

func TestSettingsEnsureDefaultsPaymentMethods(t *testing.T) {
	repo := &fakeSettingsRepository{}
	svc := newSettingsService(t, repo, &fakeAuditRepository{})
	if _, err := svc.Ensure(adminContext(), ShopSettingsInput{
		Name: "Shop", Currency: "USD", Timezone: "UTC", TaxRate: "0",
	}); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if !strings.Contains(repo.settings.PaymentMethods, "cash") {
		t.Errorf("payment methods = %q, want cash,qr", repo.settings.PaymentMethods)
	}
}
