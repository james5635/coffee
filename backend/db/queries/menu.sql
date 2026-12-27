-- name: ListActiveCategories :many
SELECT * FROM categories
WHERE is_active AND NOT is_archived
ORDER BY sort_order, name;

-- name: CreateCategory :one
INSERT INTO categories (name, description, sort_order)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListAvailableProducts :many
SELECT p.id, p.category_id, c.name AS category_name, p.name, p.description,
       p.price, p.sku, p.image_url, p.is_available, p.created_at, p.updated_at
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.is_available AND NOT p.is_archived
  AND (p.category_id IS NULL OR (c.is_active AND NOT c.is_archived))
ORDER BY c.sort_order NULLS LAST, c.name, p.name;

-- name: GetSellableProduct :one
SELECT p.id, p.category_id, p.name, p.description, p.price, p.sku,
       p.is_available, p.created_at, p.updated_at
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.id = $1
  AND p.is_available
  AND NOT p.is_archived
  AND (p.category_id IS NULL OR (c.is_active AND NOT c.is_archived))
FOR SHARE OF p;

-- name: ListProductsByCategory :many
SELECT * FROM products
WHERE category_id = $1
ORDER BY name;

-- name: CreateProduct :one
INSERT INTO products (category_id, name, description, price, sku, is_available)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: SetProductAvailability :execrows
UPDATE products
SET is_available = $2, updated_at = now()
WHERE id = $1;

-- name: ListProductModifierGroups :many
SELECT g.id AS group_id, g.name AS group_name, g.min_selections, g.max_selections,
       g.is_required, pmg.sort_order AS product_sort_order,
       m.id AS modifier_id, m.name AS modifier_name,
       m.price_delta, m.is_available, m.sort_order
FROM product_modifier_groups pmg
JOIN modifier_groups g ON g.id = pmg.group_id AND g.is_active
LEFT JOIN modifiers m ON m.group_id = g.id AND m.is_available
WHERE pmg.product_id = $1
ORDER BY pmg.sort_order, m.sort_order NULLS LAST, m.name NULLS LAST;

-- name: ListActiveModifiersInGroup :many
SELECT id, group_id, name, price_delta, is_available, sort_order
FROM modifiers
WHERE group_id = $1 AND is_available
ORDER BY sort_order, name;

-- name: GetShopSettings :one
SELECT * FROM shop_settings
WHERE id = 1;

-- name: UpdateShopSettings :one
UPDATE shop_settings
SET name = $1, currency = $2, timezone = $3, tax_rate = $4,
    receipt_footer = $5, payment_methods = $6,
    updated_at = now(), updated_by = $7
WHERE id = 1
RETURNING *;

-- name: GetCategoryByName :one
SELECT * FROM categories
WHERE name = $1;

-- name: GetModifierGroupByName :one
SELECT id, name, min_selections, max_selections, is_required, is_active
FROM modifier_groups
WHERE name = $1;

-- name: CreateModifierGroup :one
INSERT INTO modifier_groups (name, min_selections, max_selections, is_required)
VALUES ($1, $2, $3, $4)
RETURNING id, name, min_selections, max_selections, is_required, is_active;

-- name: CreateModifier :one
INSERT INTO modifiers (group_id, name, price_delta, sort_order)
VALUES ($1, $2, $3, $4)
ON CONFLICT (group_id, name) DO UPDATE
SET price_delta = EXCLUDED.price_delta, sort_order = EXCLUDED.sort_order
RETURNING id, group_id, name, price_delta, is_available, sort_order;

-- name: AttachModifierGroup :exec
INSERT INTO product_modifier_groups (product_id, group_id, sort_order)
VALUES ($1, $2, $3)
ON CONFLICT (product_id, group_id) DO NOTHING;

-- name: SetProductImage :exec
UPDATE products
SET image_url = $2, updated_at = now()
WHERE id = $1;

-- name: GetProductByID :one
SELECT id, category_id, name, description, price, sku, is_available,
       image_url, is_archived, created_at, updated_at
FROM products
WHERE id = $1;

-- name: UpdateCategory :one
UPDATE categories
SET name = $2, description = $3, sort_order = $4, is_active = $5
WHERE id = $1
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET category_id = $2, name = $3, description = $4, price = $5, sku = $6,
    is_available = $7, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateModifierGroup :one
UPDATE modifier_groups
SET name = $2, min_selections = $3, max_selections = $4, is_required = $5,
    is_active = $6
WHERE id = $1
RETURNING id, name, min_selections, max_selections, is_required, is_active;

-- name: UpdateModifier :one
UPDATE modifiers
SET name = $2, price_delta = $3, sort_order = $4, is_available = $5
WHERE id = $1
RETURNING id, group_id, name, price_delta, is_available, sort_order;

-- name: GetModifierByID :one
SELECT id, group_id, name, price_delta, is_available, sort_order
FROM modifiers
WHERE id = $1;

-- name: DetachModifierGroup :exec
DELETE FROM product_modifier_groups
WHERE product_id = $1 AND group_id = $2;

-- name: ArchiveProduct :execrows
UPDATE products
SET is_archived = TRUE, updated_at = now()
WHERE id = $1;

-- name: RestoreProduct :execrows
UPDATE products
SET is_archived = FALSE, updated_at = now()
WHERE id = $1;

-- name: EnsureShopSettings :exec
INSERT INTO shop_settings (id, name, currency, timezone, tax_rate)
VALUES (1, $1, $2, $3, $4)
ON CONFLICT (id) DO NOTHING;

-- name: GetProductBySku :one
SELECT * FROM products
WHERE sku = $1;

-- name: ListAllCategories :many
SELECT * FROM categories
ORDER BY sort_order, name;

-- name: ArchiveCategory :execrows
UPDATE categories SET is_archived = TRUE, is_active = FALSE WHERE id = $1;

-- name: RestoreCategory :execrows
UPDATE categories SET is_archived = FALSE WHERE id = $1;

-- name: ListStaffProducts :many
SELECT * FROM products
ORDER BY name;
