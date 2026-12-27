-- name: ListInventoryItems :many
SELECT i.id, i.name, i.unit, i.quantity, i.low_stock_threshold,
       i.supplier_id, s.name AS supplier_name, i.unit_cost, i.is_active, i.updated_at
FROM inventory_items i
LEFT JOIN suppliers s ON s.id = i.supplier_id
WHERE i.is_active
ORDER BY i.name;

-- name: ListLowStockInventory :many
SELECT id, name, unit, quantity, low_stock_threshold, supplier_id, unit_cost, updated_at
FROM inventory_items
WHERE is_active AND quantity <= low_stock_threshold
ORDER BY quantity - low_stock_threshold, name;

-- name: CreateInventoryItem :one
INSERT INTO inventory_items (name, unit, quantity, low_stock_threshold, supplier_id, unit_cost)
VALUES ($1, $2, 0, $3, $4, $5)
RETURNING id, name, unit, quantity, low_stock_threshold, supplier_id, unit_cost, is_active, updated_at;

-- name: AddStockMovement :one
WITH updated_item AS (
    UPDATE inventory_items
    SET quantity = inventory_items.quantity + $2, updated_at = now()
    WHERE inventory_items.id = $1
      AND inventory_items.quantity + $2 >= 0
    RETURNING inventory_items.id
), movement AS (
    INSERT INTO stock_movements (inventory_item_id, quantity_delta, reason, note, recorded_by)
    SELECT $1, $2, $3, $4, $5 FROM updated_item
    RETURNING id, inventory_item_id, quantity_delta, reason, note, recorded_by, created_at
)
SELECT * FROM movement;

-- name: ListStockMovements :many
SELECT id, inventory_item_id, quantity_delta, reason, note, recorded_by, created_at
FROM stock_movements
WHERE inventory_item_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ListSuppliers :many
SELECT id, name, contact_name, email, phone, notes, is_active, created_at
FROM suppliers
WHERE is_active
ORDER BY name;

-- name: CreateSupplier :one
INSERT INTO suppliers (name, contact_name, email, phone, notes)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, contact_name, email, phone, notes, is_active, created_at;

-- name: GetSupplierByName :one
SELECT id, name, contact_name, email, phone, notes, is_active, created_at
FROM suppliers
WHERE name = $1;

-- name: GetInventoryItemByID :one
SELECT id, name, unit, quantity, low_stock_threshold, supplier_id, unit_cost, is_active, updated_at
FROM inventory_items
WHERE id = $1;

-- name: UpdateInventoryItem :one
UPDATE inventory_items
SET name = $2, low_stock_threshold = $3, unit_cost = $4, supplier_id = $5, is_active = $6, updated_at = now()
WHERE id = $1
RETURNING id, name, unit, quantity, low_stock_threshold, supplier_id, unit_cost, is_active, updated_at;

-- name: GetInventoryItemByName :one
SELECT id, name, unit, quantity, low_stock_threshold, supplier_id, unit_cost, is_active, updated_at
FROM inventory_items
WHERE name = $1;

-- name: CreateProductRecipe :exec
INSERT INTO product_recipes (product_id, inventory_item_id, quantity, yield, preparation_instructions)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (product_id, inventory_item_id) DO NOTHING;

-- name: HasStockMovement :one
SELECT EXISTS (
    SELECT 1 FROM stock_movements
    WHERE inventory_item_id = $1 AND note = $2
);

-- name: ListProductRecipes :many
SELECT r.product_id, r.inventory_item_id, r.quantity, r.yield, r.preparation_instructions,
       i.name AS ingredient_name, i.unit AS ingredient_unit, i.quantity AS ingredient_quantity
FROM product_recipes r
JOIN inventory_items i ON i.id = r.inventory_item_id
WHERE r.product_id = $1
ORDER BY i.name;

-- name: UpdateProductRecipe :exec
UPDATE product_recipes
SET quantity = $2, yield = $3, preparation_instructions = $4
WHERE product_id = $1 AND inventory_item_id = $5;

-- name: DeleteProductRecipe :exec
DELETE FROM product_recipes
WHERE product_id = $1 AND inventory_item_id = $2;

-- name: GetSupplierByID :one
SELECT id, name, contact_name, email, phone, notes, is_active, created_at
FROM suppliers
WHERE id = $1;

-- name: UpdateSupplier :one
UPDATE suppliers
SET name = $2, contact_name = $3, email = $4, phone = $5, notes = $6, is_active = $7
WHERE id = $1
RETURNING id, name, contact_name, email, phone, notes, is_active, created_at;

-- name: ListAllSuppliers :many
SELECT id, name, contact_name, email, phone, notes, is_active, created_at
FROM suppliers
ORDER BY name;
