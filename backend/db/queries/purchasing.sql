-- name: CreatePurchaseOrder :one
INSERT INTO purchase_orders (supplier_id, notes, created_by)
VALUES ($1, $2, $3)
RETURNING id, supplier_id, status, ordered_at, received_at, cancelled_at,
          notes, created_by, created_at, updated_at;

-- name: GetPurchaseOrder :one
SELECT id, supplier_id, status, ordered_at, received_at, cancelled_at,
       notes, created_by, created_at, updated_at
FROM purchase_orders
WHERE id = $1;

-- name: GetPurchaseOrderForUpdate :one
-- Locks the purchase order row so concurrent receipts serialize on it.
SELECT id, supplier_id, status, ordered_at, received_at, cancelled_at,
       notes, created_by, created_at, updated_at
FROM purchase_orders
WHERE id = $1
FOR UPDATE;

-- name: ListPurchaseOrders :many
SELECT id, supplier_id, status, ordered_at, received_at, cancelled_at,
       notes, created_by, created_at, updated_at
FROM purchase_orders
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: UpdatePurchaseOrder :exec
UPDATE purchase_orders
SET supplier_id = $2, notes = $3, updated_at = now()
WHERE id = $1;

-- name: UpdatePurchaseOrderStatus :exec
UPDATE purchase_orders
SET status = $2,
    ordered_at = CASE WHEN $2 = 'ordered' AND ordered_at IS NULL THEN now() ELSE ordered_at END,
    received_at = CASE WHEN $2 = 'received' AND received_at IS NULL THEN now() ELSE received_at END,
    cancelled_at = CASE WHEN $2 = 'cancelled' AND cancelled_at IS NULL THEN now() ELSE cancelled_at END,
    updated_at = now()
WHERE id = $1;

-- name: CreatePurchaseOrderLine :one
INSERT INTO purchase_order_lines (purchase_order_id, inventory_item_id, quantity, received_quantity, unit_cost)
VALUES ($1, $2, $3, 0, $4)
RETURNING id, purchase_order_id, inventory_item_id, quantity, received_quantity, unit_cost;

-- name: GetPurchaseOrderLine :one
SELECT id, purchase_order_id, inventory_item_id, quantity, received_quantity, unit_cost
FROM purchase_order_lines
WHERE id = $1;

-- name: ListPurchaseOrderLines :many
SELECT id, purchase_order_id, inventory_item_id, quantity, received_quantity, unit_cost
FROM purchase_order_lines
WHERE purchase_order_id = $1
ORDER BY id;

-- name: ListPurchaseOrderLinesForUpdate :many
-- Locks the receipt lines so the received_quantity check and the stock
-- movement that follows cannot race with a concurrent receipt.
SELECT id, purchase_order_id, inventory_item_id, quantity, received_quantity, unit_cost
FROM purchase_order_lines
WHERE purchase_order_id = $1
ORDER BY id
FOR UPDATE;

-- name: UpdatePurchaseOrderLine :exec
UPDATE purchase_order_lines
SET quantity = $2, unit_cost = $3
WHERE id = $1 AND purchase_order_id = $4;

-- name: DeletePurchaseOrderLine :exec
DELETE FROM purchase_order_lines
WHERE id = $1 AND purchase_order_id = $2;

-- name: ReceivePurchaseOrderLine :exec
UPDATE purchase_order_lines
SET received_quantity = $2
WHERE id = $1 AND purchase_order_id = $3 AND $2 <= quantity;
