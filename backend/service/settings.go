package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

// ShopSettingsInput is the configurable shop identity and defaults.
type ShopSettingsInput struct {
	Name     string
	Currency string
	Timezone string
	TaxRate  string
}

// SettingsService owns the singleton shop settings row.
type SettingsService interface {
	Get(ctx context.Context) (db.ShopSetting, error)
	Ensure(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error)
}

type settingsService struct {
	repository repository.OrderRepository
}

func NewSettingsService(repo repository.OrderRepository) SettingsService {
	return &settingsService{repository: repo}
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

// Ensure inserts the default settings row when it does not exist yet
// (bootstrap/admin operation).
func (s *settingsService) Ensure(ctx context.Context, input ShopSettingsInput) (db.ShopSetting, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.ShopSetting{}, err
	}
	if err := requirePermission(principal, "settings.manage"); err != nil {
		return db.ShopSetting{}, err
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if input.Name == "" || len(input.Currency) != 3 {
		return db.ShopSetting{}, fmt.Errorf("%w: invalid shop settings", ErrInvalidInput)
	}
	rate, err := utils.ParseTaxRate(input.TaxRate)
	if err != nil {
		return db.ShopSetting{}, fmt.Errorf("%w: invalid tax rate", ErrInvalidInput)
	}
	taxRate := fmt.Sprintf("%d.%05d", int64(rate)/100000, int64(rate)%100000)
	if err := s.repository.EnsureShopSettings(ctx, db.EnsureShopSettingsParams{
		Name: input.Name, Currency: input.Currency, Timezone: input.Timezone, TaxRate: taxRate,
	}); err != nil {
		return db.ShopSetting{}, fmt.Errorf("ensure shop settings: %w", err)
	}
	return s.repository.GetShopSettings(ctx)
}
