package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

type promotionService struct {
	repository repository.PromotionRepository
}

func NewPromotionService(repository repository.PromotionRepository) PromotionService {
	return &promotionService{repository: repository}
}

func (s *promotionService) CreatePromotion(ctx context.Context, input CreatePromotionInput) (db.Promotion, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Promotion{}, err
	}
	if err := validatePromotionInput(input); err != nil {
		return db.Promotion{}, err
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Promotion{}, err
	}
	startsAt := input.StartsAt.UTC()
	var endsAt sql.NullTime
	if input.EndsAt != nil {
		endsAt = sql.NullTime{Time: input.EndsAt.UTC(), Valid: true}
		if !endsAt.Time.After(startsAt) {
			return db.Promotion{}, fmt.Errorf("%w: ends_at must be after starts_at", ErrInvalidInput)
		}
	}
	var maxDiscount sql.NullString
	if input.MaxDiscount != nil && *input.MaxDiscount != "" {
		if _, err := utils.ParseMoney(*input.MaxDiscount); err != nil {
			return db.Promotion{}, fmt.Errorf("%w: invalid max discount", ErrInvalidInput)
		}
		maxDiscount = sql.NullString{String: *input.MaxDiscount, Valid: true}
	}
	var totalUses sql.NullInt32
	if input.TotalUses != nil {
		totalUses = sql.NullInt32{Int32: *input.TotalUses, Valid: true}
	}
	var usesPerCustomer sql.NullInt32
	if input.UsesPerCustomer != nil {
		usesPerCustomer = sql.NullInt32{Int32: *input.UsesPerCustomer, Valid: true}
	}
	params := db.CreatePromotionParams{
		Code:            strings.TrimSpace(input.Code),
		Name:            strings.TrimSpace(input.Name),
		Description:     strings.TrimSpace(input.Description),
		Type:            input.Type,
		Value:           strings.TrimSpace(input.Value),
		MinSubtotal:     normalizedSubtotal(input.MinSubtotal),
		MaxDiscount:     maxDiscount,
		TotalUses:       totalUses,
		UsesPerCustomer: usesPerCustomer,
		IsActive:        input.IsActive,
		StartsAt:        startsAt,
		EndsAt:          endsAt,
		CreatedBy:       nullInt64(&principal.UserID),
	}
	after := fmt.Sprintf("code=%s name=%s type=%s value=%s min_subtotal=%s active=%v",
		params.Code, params.Name, params.Type, params.Value, params.MinSubtotal, params.IsActive)
	promotion, err := s.repository.CreatePromotionWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "promotion",
		AfterSummary: after,
	})
	if err != nil {
		return db.Promotion{}, fmt.Errorf("create promotion: %w", err)
	}
	return promotion, nil
}

// GetPromotion returns a promotion. Admins see every promotion; other roles
// only currently-active public ones (BR-ACC-02, BR-PROMO-01).
func (s *promotionService) GetPromotion(ctx context.Context, id int64) (db.Promotion, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Promotion{}, err
	}
	if id < 1 {
		return db.Promotion{}, fmt.Errorf("%w: promotion is required", ErrInvalidInput)
	}
	promotion, err := s.repository.GetPromotionByID(ctx, id)
	if err != nil {
		return db.Promotion{}, serviceRepositoryError(err)
	}
	if principal.HasRole(OrderAdmin) {
		return promotion, nil
	}
	if err := requirePermission(principal, "promotion.read"); err != nil {
		return db.Promotion{}, err
	}
	if !activeNow(promotion) {
		return db.Promotion{}, ErrNotFound
	}
	return promotion, nil
}

// activeNow reports whether a promotion is active and inside its validity
// window.
func activeNow(promotion db.Promotion) bool {
	if !promotion.IsActive {
		return false
	}
	now := time.Now().UTC()
	if now.Before(promotion.StartsAt) {
		return false
	}
	if promotion.EndsAt.Valid && now.After(promotion.EndsAt.Time) {
		return false
	}
	return true
}

func (s *promotionService) ListPromotions(ctx context.Context, isActive *bool, pageSize, pageOffset int32) ([]db.Promotion, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	return s.repository.ListPromotions(ctx, isActive, pageSize, pageOffset)
}

func (s *promotionService) ListActivePublicPromotions(ctx context.Context) ([]db.Promotion, error) {
	// BR-ACC-04: only the catalog is anonymous; promotions require a principal.
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "promotion.read"); err != nil {
		return nil, err
	}
	return s.repository.ListActivePublicPromotions(ctx)
}

func (s *promotionService) UpdatePromotion(ctx context.Context, id int64, input UpdatePromotionInput) (db.Promotion, error) {
	if err := requireAdmin(ctx); err != nil {
		return db.Promotion{}, err
	}
	if id < 1 {
		return db.Promotion{}, fmt.Errorf("%w: promotion is required", ErrInvalidInput)
	}
	current, err := s.repository.GetPromotionByID(ctx, id)
	if err != nil {
		return db.Promotion{}, serviceRepositoryError(err)
	}
	before := promotionSummary(current)
	code := derefString(input.Code)
	if code != "" {
		code = strings.TrimSpace(code)
	}
	name := derefString(input.Name)
	if name != "" {
		name = strings.TrimSpace(name)
	}
	description := derefString(input.Description)
	promotionType := current.Type
	if input.Type != nil {
		promotionType = *input.Type
	}
	value := current.Value
	if input.Value != nil {
		value = strings.TrimSpace(*input.Value)
	}
	minSubtotal := current.MinSubtotal
	if input.MinSubtotal != nil {
		minSubtotal = strings.TrimSpace(*input.MinSubtotal)
	}
	var maxDiscount sql.NullString
	if input.MaxDiscount != nil {
		if *input.MaxDiscount == "" {
			maxDiscount = sql.NullString{}
		} else if _, err := utils.ParseMoney(*input.MaxDiscount); err != nil {
			return db.Promotion{}, fmt.Errorf("%w: invalid max discount", ErrInvalidInput)
		} else {
			maxDiscount = sql.NullString{String: *input.MaxDiscount, Valid: true}
		}
	} else {
		maxDiscount = current.MaxDiscount
	}
	var totalUses sql.NullInt32
	if input.TotalUses != nil {
		totalUses = sql.NullInt32{Int32: *input.TotalUses, Valid: true}
	} else {
		totalUses = current.TotalUses
	}
	var usesPerCustomer sql.NullInt32
	if input.UsesPerCustomer != nil {
		usesPerCustomer = sql.NullInt32{Int32: *input.UsesPerCustomer, Valid: true}
	} else {
		usesPerCustomer = current.UsesPerCustomer
	}
	isActive := current.IsActive
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	startsAt := current.StartsAt
	if input.StartsAt != nil {
		startsAt = input.StartsAt.UTC()
	}
	var endsAt sql.NullTime
	if input.EndsAt != nil {
		endsAt = sql.NullTime{Time: input.EndsAt.UTC(), Valid: true}
	} else {
		endsAt = current.EndsAt
	}
	if endsAt.Valid && !endsAt.Time.After(startsAt) {
		return db.Promotion{}, fmt.Errorf("%w: ends_at must be after starts_at", ErrInvalidInput)
	}
	// Validate the resulting promotion.
	if err := validatePromotionValues(promotionType, value, minSubtotal, maxDiscount); err != nil {
		return db.Promotion{}, err
	}
	params := db.UpdatePromotionParams{
		ID:              id,
		Code:            code,
		Name:            name,
		Description:     description,
		Type:            promotionType,
		Value:           value,
		MinSubtotal:     minSubtotal,
		MaxDiscount:     maxDiscount,
		TotalUses:       totalUses,
		UsesPerCustomer: usesPerCustomer,
		IsActive:        isActive,
		StartsAt:        startsAt,
		EndsAt:          endsAt,
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Promotion{}, err
	}
	after := fmt.Sprintf("code=%s name=%s type=%s value=%s min_subtotal=%s active=%v",
		params.Code, params.Name, params.Type, params.Value, params.MinSubtotal, params.IsActive)
	promotion, err := s.repository.UpdatePromotionWithAudit(ctx, params, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update", Entity: "promotion",
		BeforeSummary: before, AfterSummary: after,
	})
	if err != nil {
		return db.Promotion{}, fmt.Errorf("update promotion: %w", err)
	}
	return promotion, nil
}

func (s *promotionService) DeactivatePromotion(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	if id < 1 {
		return fmt.Errorf("%w: promotion is required", ErrInvalidInput)
	}
	current, err := s.repository.GetPromotionByID(ctx, id)
	if err != nil {
		return serviceRepositoryError(err)
	}
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if err := s.repository.DeactivatePromotionWithAudit(ctx, id, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "deactivate", Entity: "promotion",
		BeforeSummary: promotionSummary(current), AfterSummary: "is_active=false",
	}); err != nil {
		return fmt.Errorf("deactivate promotion: %w", err)
	}
	return nil
}

// promotionLookup is the query surface shared by the promotion repository and
// the order-placement transaction, so promotion eligibility is validated by one
// implementation (BR-PROMO-01..05).
type promotionLookup interface {
	GetPromotionByCode(ctx context.Context, code string) (db.Promotion, error)
	CountPromotionUses(ctx context.Context, promotionID int64) (int32, error)
	CountPromotionUsesByCustomer(ctx context.Context, promotionID, customerID int64) (int32, error)
}

func (s *promotionService) ApplyPromotion(ctx context.Context, code string, subtotal Money, customerID *int64) (db.Promotion, Money, error) {
	return pricePromotion(ctx, s.repository, code, subtotal, customerID)
}

// pricePromotion validates a promotion code against a subtotal and returns the
// promotion with the discount in cents (capped at the subtotal, BR-PRICE-03).
func pricePromotion(ctx context.Context, lookup promotionLookup, code string, subtotal Money, customerID *int64) (db.Promotion, Money, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return db.Promotion{}, 0, fmt.Errorf("%w: promotion code is required", ErrInvalidInput)
	}
	promotion, err := lookup.GetPromotionByCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return db.Promotion{}, 0, fmt.Errorf("%w: unknown promotion code", ErrInvalidInput)
		}
		return db.Promotion{}, 0, fmt.Errorf("get promotion: %w", err)
	}
	if !promotion.IsActive {
		return db.Promotion{}, 0, fmt.Errorf("%w: promotion is not active", ErrInvalidInput)
	}
	now := time.Now().UTC()
	if now.Before(promotion.StartsAt) {
		return db.Promotion{}, 0, fmt.Errorf("%w: promotion has not started yet", ErrInvalidInput)
	}
	if promotion.EndsAt.Valid && now.After(promotion.EndsAt.Time) {
		return db.Promotion{}, 0, fmt.Errorf("%w: promotion has expired", ErrInvalidInput)
	}
	var minSubtotal Money
	if strings.TrimSpace(promotion.MinSubtotal) != "" {
		minSubtotal, err = utils.ParseMoney(promotion.MinSubtotal)
		if err != nil {
			return db.Promotion{}, 0, fmt.Errorf("invalid promotion min subtotal: %w", err)
		}
	}
	if subtotal < minSubtotal {
		return db.Promotion{}, 0, fmt.Errorf("%w: order subtotal below promotion minimum subtotal", ErrInvalidInput)
	}
	if promotion.TotalUses.Valid {
		used, err := lookup.CountPromotionUses(ctx, promotion.ID)
		if err != nil {
			return db.Promotion{}, 0, fmt.Errorf("count promotion uses: %w", err)
		}
		if used >= promotion.TotalUses.Int32 {
			return db.Promotion{}, 0, fmt.Errorf("%w: promotion usage limit reached", ErrInvalidInput)
		}
	}
	if promotion.UsesPerCustomer.Valid && customerID != nil {
		used, err := lookup.CountPromotionUsesByCustomer(ctx, promotion.ID, *customerID)
		if err != nil {
			return db.Promotion{}, 0, fmt.Errorf("count promotion uses by customer: %w", err)
		}
		if used >= promotion.UsesPerCustomer.Int32 {
			return db.Promotion{}, 0, fmt.Errorf("%w: promotion usage limit per customer reached", ErrInvalidInput)
		}
	}
	value, err := utils.ParseMoney(promotion.Value)
	if err != nil {
		return db.Promotion{}, 0, fmt.Errorf("invalid promotion value: %w", err)
	}
	discount, err := computePromotionDiscount(subtotal, promotion.Type, value, promotion.MaxDiscount)
	if err != nil {
		return db.Promotion{}, 0, err
	}
	return promotion, discount, nil
}

// validatePromotionInput validates a create promotion input (BR-PROMO-02, BR-PROMO-04).
func validatePromotionInput(input CreatePromotionInput) error {
	if strings.TrimSpace(input.Code) == "" {
		return fmt.Errorf("%w: promotion code is required", ErrInvalidInput)
	}
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("%w: promotion name is required", ErrInvalidInput)
	}
	if input.Type != "percentage" && input.Type != "fixed" {
		return fmt.Errorf("%w: promotion type must be percentage or fixed", ErrInvalidInput)
	}
	if _, err := utils.ParseMoney(input.Value); err != nil {
		return fmt.Errorf("%w: invalid promotion value", ErrInvalidInput)
	}
	if _, err := utils.ParseMoney(normalizedSubtotal(input.MinSubtotal)); err != nil {
		return fmt.Errorf("%w: invalid minimum subtotal", ErrInvalidInput)
	}
	var maxDiscount sql.NullString
	if input.MaxDiscount != nil && *input.MaxDiscount != "" {
		maxDiscount = sql.NullString{String: *input.MaxDiscount, Valid: true}
	}
	return validatePromotionValues(input.Type, input.Value, normalizedSubtotal(input.MinSubtotal), maxDiscount)
}

func validatePromotionValues(pType, value, minSubtotal string, maxDiscount sql.NullString) error {
	valueMoney, err := utils.ParseMoney(value)
	if err != nil {
		return fmt.Errorf("%w: invalid promotion value", ErrInvalidInput)
	}
	if valueMoney <= 0 {
		return fmt.Errorf("%w: promotion value must be greater than zero", ErrInvalidInput)
	}
	if pType == "percentage" && valueMoney > 10000 {
		// 10000 cents = 100.00%
		return fmt.Errorf("%w: percentage value must be <= 100", ErrInvalidInput)
	}
	if _, err := utils.ParseMoney(minSubtotal); err != nil {
		return fmt.Errorf("%w: invalid minimum subtotal", ErrInvalidInput)
	}
	if maxDiscount.Valid {
		if _, err := utils.ParseMoney(maxDiscount.String); err != nil {
			return fmt.Errorf("%w: invalid max discount", ErrInvalidInput)
		}
	}
	return nil
}

// computePromotionDiscount computes the discount amount in cents, capped at the
// subtotal so it can never make the discounted subtotal negative (BR-PRICE-03).
func computePromotionDiscount(subtotal Money, pType string, value Money, maxDiscount sql.NullString) (Money, error) {
	var discount Money
	switch pType {
	case "percentage":
		// discount = subtotal * value / 10000 (value stored as cents, e.g. 10% = 1000).
		product := new(big.Int).Mul(big.NewInt(int64(subtotal)), big.NewInt(int64(value)))
		quotient := new(big.Int).Quo(product, big.NewInt(10000))
		if !quotient.IsInt64() {
			return 0, fmt.Errorf("%w: discount amount out of range", ErrInvalidInput)
		}
		discount = Money(quotient.Int64())
	case "fixed":
		discount = value
		if discount > subtotal {
			discount = subtotal
		}
	default:
		return 0, fmt.Errorf("%w: unknown promotion type", ErrInvalidInput)
	}
	if maxDiscount.Valid {
		max, err := utils.ParseMoney(maxDiscount.String)
		if err != nil {
			return 0, fmt.Errorf("invalid max discount: %w", err)
		}
		if discount > max {
			discount = max
		}
	}
	if discount > subtotal {
		discount = subtotal
	}
	return discount, nil
}

func promotionSummary(p db.Promotion) string {
	return fmt.Sprintf("code=%s name=%s type=%s value=%s min_subtotal=%s max_discount=%s active=%v",
		p.Code, p.Name, p.Type, p.Value, p.MinSubtotal, derefNullString(p.MaxDiscount), p.IsActive)
}

// normalizedSubtotal treats an omitted minimum subtotal as zero.
func normalizedSubtotal(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "0.00"
	}
	return value
}
