-- +goose Up
-- BR-RCP-02: recipe yield (>= 1) and optional preparation instructions.
ALTER TABLE product_recipes
  ADD COLUMN IF NOT EXISTS yield NUMERIC(14,3) NOT NULL DEFAULT 1 CHECK (yield >= 1);
ALTER TABLE product_recipes
  ADD COLUMN IF NOT EXISTS preparation_instructions TEXT NOT NULL DEFAULT '';

-- BR-INV-02: stock movement types include "adjustment" (manual adjustment).
ALTER TABLE stock_movements
  DROP CONSTRAINT IF EXISTS stock_movements_reason_check;
ALTER TABLE stock_movements
  ADD CONSTRAINT stock_movements_reason_check
  CHECK (reason IN ('purchase', 'sale', 'waste', 'adjustment', 'return'));

-- BR-PUR: purchase orders and purchase order lines.
CREATE TABLE IF NOT EXISTS purchase_orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    supplier_id BIGINT NOT NULL REFERENCES suppliers(id) ON DELETE RESTRICT,
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'ordered', 'received', 'cancelled')),
    ordered_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    notes TEXT NOT NULL DEFAULT '',
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS purchase_orders_supplier_id_idx ON purchase_orders(supplier_id);
CREATE INDEX IF NOT EXISTS purchase_orders_status_idx ON purchase_orders(status);

CREATE TABLE IF NOT EXISTS purchase_order_lines (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    purchase_order_id BIGINT NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    inventory_item_id BIGINT NOT NULL REFERENCES inventory_items(id) ON DELETE RESTRICT,
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    received_quantity NUMERIC(14,3) NOT NULL DEFAULT 0 CHECK (received_quantity >= 0),
    unit_cost NUMERIC(12,4) NOT NULL CHECK (unit_cost >= 0),
    CONSTRAINT purchase_order_lines_no_over_receive
        CHECK (received_quantity <= quantity)
);

CREATE INDEX IF NOT EXISTS purchase_order_lines_order_idx ON purchase_order_lines(purchase_order_id);
CREATE INDEX IF NOT EXISTS purchase_order_lines_item_idx ON purchase_order_lines(inventory_item_id);

-- BR-PUR-05 / permission matrix: Suppliers and Purchasing are admin-only.
INSERT INTO permissions (code, description) VALUES
    ('supplier.manage', 'Create, update, and deactivate suppliers'),
    ('purchase_order.manage', 'Create and manage purchase orders')
ON CONFLICT (code) DO NOTHING;

-- Admin holds every permission (see four_role_model migration); grant to admin
-- explicitly so the new permissions take effect even if re-run.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin' AND p.code IN ('supplier.manage', 'purchase_order.manage')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'admin'
  AND p.code IN ('supplier.manage', 'purchase_order.manage');

DELETE FROM permissions WHERE code IN ('supplier.manage', 'purchase_order.manage');

DROP INDEX IF EXISTS purchase_order_lines_item_idx;
DROP INDEX IF EXISTS purchase_order_lines_order_idx;
DROP TABLE IF EXISTS purchase_order_lines;
DROP INDEX IF EXISTS purchase_orders_status_idx;
DROP INDEX IF EXISTS purchase_orders_supplier_id_idx;
DROP TABLE IF EXISTS purchase_orders;

ALTER TABLE stock_movements
  DROP CONSTRAINT IF EXISTS stock_movements_reason_check;
ALTER TABLE stock_movements
  ADD CONSTRAINT stock_movements_reason_check
  CHECK (reason IN ('purchase', 'sale', 'waste', 'correction', 'return'));

ALTER TABLE product_recipes
  DROP COLUMN IF EXISTS preparation_instructions;
ALTER TABLE product_recipes
  DROP COLUMN IF EXISTS yield;
