-- +goose Up
-- Backend completion: payment methods, order types, status history, settings,
-- category archival, and the permission grants the four-role matrix requires.

-- BR-PAY-01: cash and QR are the in-scope payment methods. Historical rows may
-- still carry the legacy card/online/other values, so they stay allowed.
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments
  ADD CONSTRAINT payments_method_check
  CHECK (method IN ('cash', 'qr', 'card', 'online', 'other'));

-- FR-ORD-01: order types are walk-in, takeaway and dine-in.
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_order_type_check;
UPDATE orders SET order_type = 'takeaway' WHERE order_type = 'delivery';
ALTER TABLE orders
  ADD CONSTRAINT orders_order_type_check
  CHECK (order_type IN ('walk_in', 'takeaway', 'dine_in'));

-- BR-PRICE-05: the tax rate is snapshotted on the order at creation.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS tax_rate NUMERIC(6,5) NOT NULL DEFAULT 0;

-- BR-PRICE-04: manual discounts are tracked separately from promotions.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS manual_discount NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (manual_discount >= 0);

-- BR-PREP-01: the preparation queue is FIFO by the moment an order was accepted.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS accepted_at TIMESTAMPTZ;

-- BR-ORD-09: every status change is recorded with actor, timestamp and states.
CREATE TABLE IF NOT EXISTS order_status_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS order_status_history_order_idx
    ON order_status_history(order_id, created_at);

-- FR-SET-01: receipt footer and the enabled payment methods.
ALTER TABLE shop_settings
    ADD COLUMN IF NOT EXISTS receipt_footer TEXT NOT NULL DEFAULT '';
ALTER TABLE shop_settings
    ADD COLUMN IF NOT EXISTS payment_methods TEXT NOT NULL DEFAULT 'cash,qr';

-- FR-CAT-01: categories can be archived (hidden from every catalog).
ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS is_archived BOOLEAN NOT NULL DEFAULT FALSE;

-- Permission matrix alignment (FR 1.2, BR-ACC-02).
INSERT INTO permissions (code, description) VALUES
    ('report.inventory.read', 'View inventory reports'),
    ('report.financial.read', 'View financial reports'),
    ('audit.read', 'Search and read audit logs')
ON CONFLICT (code) DO NOTHING;

-- Admin holds every permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin'
  AND p.code IN ('report.inventory.read', 'report.financial.read', 'audit.read')
ON CONFLICT DO NOTHING;

-- Cashier: Orders = Manage (accept/complete), Payments = Manage (refunds),
-- Reports = Limited (today's sales), Preparation = View.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'order.update_status', 'payment.refund', 'report.sales.read',
    'order.read.preparation_queue', 'order.read.all'
)
WHERE r.name = 'cashier'
ON CONFLICT DO NOTHING;

-- Barista: Product management = View (the preparation queue shows products).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'product.read'
WHERE r.name = 'barista'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'cashier'
  AND p.code IN (
      'order.update_status', 'payment.refund', 'report.sales.read',
      'order.read.preparation_queue', 'order.read.all'
  );

DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'barista'
  AND p.code = 'product.read';

DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'admin'
  AND p.code IN ('report.inventory.read', 'report.financial.read', 'audit.read');

DELETE FROM permissions WHERE code IN (
    'report.inventory.read', 'report.financial.read', 'audit.read'
);

ALTER TABLE categories DROP COLUMN IF EXISTS is_archived;

ALTER TABLE shop_settings DROP COLUMN IF EXISTS payment_methods;
ALTER TABLE shop_settings DROP COLUMN IF EXISTS receipt_footer;

DROP TABLE IF EXISTS order_status_history;

ALTER TABLE orders DROP COLUMN IF EXISTS accepted_at;
ALTER TABLE orders DROP COLUMN IF EXISTS tax_rate;
ALTER TABLE orders DROP COLUMN IF EXISTS manual_discount;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_order_type_check;
UPDATE orders SET order_type = 'takeaway' WHERE order_type = 'walk_in';
ALTER TABLE orders
  ADD CONSTRAINT orders_order_type_check
  CHECK (order_type IN ('takeaway', 'dine_in', 'delivery'));

ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments
  ADD CONSTRAINT payments_method_check
  CHECK (method IN ('cash', 'qr', 'card', 'online', 'other'));
