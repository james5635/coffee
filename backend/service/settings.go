package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// ShopSettingsInput is the configurable shop identity and defaults (FR-SET-01).
type ShopSettingsInput struct {
	Name           string
	Currency       string
	Timezone       string
	TaxRate        string
	ReceiptFooter  string
	PaymentMethods []string
}

// SettingsService owns the singleton shop settings row.
type SettingsService interface {
	Get(ctx context.Context) (db.ShopSetting, error)
	Update(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error)
	Ensure(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error)
}

type settingsService struct {
	repository repository.SettingsRepository
	audit      repository.AuditRepository
}

func NewSettingsService(repo repository.SettingsRepository, audit repository.AuditRepository) SettingsService {
	return &settingsService{repository: repo, audit: audit}
}

func (s *settingsService) Get(ctx context.Context) (db.ShopSetting, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if err := requirePermission(principal, "settings.read"); err != nil {
		return db.ShopSetting{}, err
	}
	return s.repository.GetShopSettings(ctx)
}

// Update validates and persists the settings, then audits the change
// (BR-SET-01, BR-SET-02, BR-AUD-01).
func (s *settingsService) Update(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if err := requirePermission(principal, "settings.manage"); err != nil {
		return db.ShopSetting{}, err
	}
	validated, taxRate, methods, err := validateSettingsInput(input)
	if err != nil {
		return db.ShopSetting{}, err
	}
	before, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return db.ShopSetting{}, fmt.Errorf("get shop settings: %w", err)
		}
		// First configuration: create the singleton row, then update it.
		before = db.ShopSetting{}
		if err := s.repository.EnsureShopSettings(ctx, db.EnsureShopSettingsParams{
			Name: validated.Name, Currency: validated.Currency, Timezone: validated.Timezone, TaxRate: taxRate,
		}); err != nil {
			return db.ShopSetting{}, fmt.Errorf("ensure shop settings: %w", err)
		}
	}
	updated, err := s.repository.UpdateShopSettings(ctx, db.UpdateShopSettingsParams{
		Name:           validated.Name,
		Currency:       validated.Currency,
		Timezone:       validated.Timezone,
		TaxRate:        taxRate,
		ReceiptFooter:  validated.ReceiptFooter,
		PaymentMethods: methods,
		UpdatedBy:      nullInt64(&principal.UserID),
	})
	if err != nil {
		return db.ShopSetting{}, fmt.Errorf("update shop settings: %w", err)
	}
	if _, err := s.audit.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:       auditActorID(principal.UserID),
		Action:        "update",
		Entity:        "settings",
		EntityID:      nullInt64(int64Pointer(int64(before.ID))),
		BeforeSummary: settingsSummary(before),
		AfterSummary:  settingsSummary(updated),
	}); err != nil {
		return db.ShopSetting{}, fmt.Errorf("record audit log: %w", err)
	}
	return updated, nil
}

// Ensure inserts the default settings row when it does not exist yet
// (bootstrap/admin operation).
func (s *settingsService) Ensure(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error) {
	if len(input.PaymentMethods) == 0 {
		input.PaymentMethods = []string{PaymentCash, PaymentQR}
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if err := requirePermission(principal, "settings.manage"); err != nil {
		return db.ShopSetting{}, err
	}
	validated, taxRate, methods, err := validateSettingsInput(input)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if err := s.repository.EnsureShopSettings(ctx, db.EnsureShopSettingsParams{
		Name: validated.Name, Currency: validated.Currency, Timezone: validated.Timezone, TaxRate: taxRate,
	}); err != nil {
		return db.ShopSetting{}, fmt.Errorf("ensure shop settings: %w", err)
	}
	current, err := s.repository.GetShopSettings(ctx)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if current.PaymentMethods != methods || current.ReceiptFooter != validated.ReceiptFooter {
		return s.repository.UpdateShopSettings(ctx, db.UpdateShopSettingsParams{
			Name: current.Name, Currency: current.Currency, Timezone: current.Timezone,
			TaxRate: current.TaxRate, ReceiptFooter: validated.ReceiptFooter,
			PaymentMethods: methods, UpdatedBy: nullInt64(&principal.UserID),
		})
	}
	return current, nil
}

// validateSettingsInput enforces BR-SET-01: tax rate in [0, 1] with five
// decimals, ISO 4217 currency, IANA timezone, and a non-empty known set of
// payment methods.
func validateSettingsInput(input ShopSettingsInput) (ShopSettingsInput, string, string, error) {
	validated := input
	validated.Name = strings.TrimSpace(input.Name)
	if validated.Name == "" {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: shop name is required", ErrInvalidInput)
	}
	validated.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if len(validated.Currency) != 3 || !isUpperAlpha(validated.Currency) {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: currency must be an ISO 4217 code", ErrInvalidInput)
	}
	validated.Timezone = strings.TrimSpace(input.Timezone)
	if validated.Timezone == "" {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: timezone is required", ErrInvalidInput)
	}
	if _, err := time.LoadLocation(validated.Timezone); err != nil {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: timezone must be a valid IANA name", ErrInvalidInput)
	}
	rate, err := utils.ParseTaxRate(input.TaxRate)
	if err != nil {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: invalid tax rate", ErrInvalidInput)
	}
	validated.ReceiptFooter = input.ReceiptFooter
	methods := make([]string, 0, len(input.PaymentMethods))
	seen := make(map[string]struct{}, len(input.PaymentMethods))
	for _, method := range input.PaymentMethods {
		method = strings.ToLower(strings.TrimSpace(method))
		if !validPaymentMethod(method) || method != PaymentCash && method != PaymentQR {
			return ShopSettingsInput{}, "", "", fmt.Errorf("%w: unknown payment method %q", ErrInvalidInput, method)
		}
		if _, exists := seen[method]; exists {
			continue
		}
		seen[method] = struct{}{}
		methods = append(methods, method)
	}
	if len(methods) == 0 {
		return ShopSettingsInput{}, "", "", fmt.Errorf("%w: at least one payment method is required", ErrInvalidInput)
	}
	return validated, utils.FormatTaxRate(rate), strings.Join(methods, ","), nil
}

func isUpperAlpha(value string) bool {
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func settingsSummary(setting db.ShopSetting) string {
	return fmt.Sprintf("name=%s currency=%s timezone=%s tax_rate=%s payment_methods=%s",
		setting.Name, setting.Currency, setting.Timezone, setting.TaxRate, setting.PaymentMethods)
}
