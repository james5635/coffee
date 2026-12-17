-- name: CreatePromotion :one
INSERT INTO promotions (
    code, name, description, type, value, min_subtotal, max_discount,
    total_uses, uses_per_customer, is_active, starts_at, ends_at, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, code, name, description, type, value, min_subtotal, max_discount,
          total_uses, uses_per_customer, is_active, starts_at, ends_at,
          created_by, created_at, updated_at;

-- name: GetPromotionByID :one
SELECT id, code, name, description, type, value, min_subtotal, max_discount,
       total_uses, uses_per_customer, is_active, starts_at, ends_at,
       created_by, created_at, updated_at
FROM promotions
WHERE id = $1;

-- name: GetPromotionByCode :one
SELECT id, code, name, description, type, value, min_subtotal, max_discount,
       total_uses, uses_per_customer, is_active, starts_at, ends_at,
       created_by, created_at, updated_at
FROM promotions
WHERE code = $1;

-- name: ListPromotions :many
SELECT id, code, name, description, type, value, min_subtotal, max_discount,
       total_uses, uses_per_customer, is_active, starts_at, ends_at,
       created_by, created_at, updated_at
FROM promotions
WHERE (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');

-- name: ListActivePublicPromotions :many
SELECT id, code, name, description, type, value, min_subtotal, max_discount,
       total_uses, uses_per_customer, is_active, starts_at, ends_at,
       created_by, created_at, updated_at
FROM promotions
WHERE is_active
  AND starts_at <= now()
  AND (ends_at IS NULL OR now() <= ends_at)
ORDER BY created_at DESC, id DESC;

-- name: UpdatePromotion :one
UPDATE promotions
SET code = $2, name = $3, description = $4, type = $5, value = $6,
    min_subtotal = $7, max_discount = $8, total_uses = $9,
    uses_per_customer = $10, is_active = $11, starts_at = $12, ends_at = $13,
    updated_at = now()
WHERE id = $1
RETURNING id, code, name, description, type, value, min_subtotal, max_discount,
          total_uses, uses_per_customer, is_active, starts_at, ends_at,
          created_by, created_at, updated_at;

-- name: DeactivatePromotion :exec
UPDATE promotions
SET is_active = FALSE, updated_at = now()
WHERE id = $1;

-- name: CountPromotionUses :one
SELECT COUNT(*)::int AS total_uses
FROM promotion_uses
WHERE promotion_id = $1;

-- name: CountPromotionUsesByCustomer :one
SELECT COUNT(*)::int AS total_uses
FROM promotion_uses
WHERE promotion_id = $1 AND customer_id = $2;

-- name: PromotionUseExistsForOrder :one
SELECT EXISTS (
    SELECT 1 FROM promotion_uses WHERE order_id = $1
) AS exists;

-- name: CreatePromotionUse :one
INSERT INTO promotion_uses (promotion_id, order_id, customer_id)
VALUES ($1, $2, $3)
RETURNING id, promotion_id, order_id, customer_id, used_at;
