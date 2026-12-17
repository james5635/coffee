-- +goose Up
-- Phase: promotions, expenses, employees, customers.

-- Permissions for the new domains.
INSERT INTO permissions (code, description) VALUES
    ('promotion.manage', 'Create, update, and deactivate promotions'),
    ('promotion.apply', 'Apply an active promotion to an order'),
    ('promotion.read', 'View active public promotions'),
    ('expense.manage', 'Create, update, and delete expenses'),
    ('customer.read', 'Search customers and view customer order history')
ON CONFLICT (code) DO NOTHING;

-- Admin holds every permission; grant the new ones explicitly.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin' AND p.code IN (
    'promotion.manage', 'promotion.apply', 'promotion.read',
    'expense.manage', 'customer.read'
)
ON CONFLICT DO NOTHING;

-- Cashier may apply promotions (matrix: Promotions = Apply for cashier).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'promotion.apply'
WHERE r.name = 'cashier'
ON CONFLICT DO NOTHING;

-- Customers may read active public promotions.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'promotion.read'
WHERE r.name = 'customer'
ON CONFLICT DO NOTHING;

-- Admin and cashier may read customers (matrix: Customers = Full admin, Manage cashier; search/order history).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'customer.read'
WHERE r.name IN ('admin', 'cashier')
ON CONFLICT DO NOTHING;

-- Promotions (BR-PROMO-01..06, BR-PRICE-03/04).
CREATE TABLE IF NOT EXISTS promotions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type TEXT NOT NULL CHECK (type IN ('percentage', 'fixed')),
    value NUMERIC(12,2) NOT NULL CHECK (value > 0),
    min_subtotal NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (min_subtotal >= 0),
    max_discount NUMERIC(12,2),
    total_uses INTEGER,
    uses_per_customer INTEGER,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    starts_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at TIMESTAMPTZ,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT promotions_percentage_range CHECK (
        type <> 'percentage' OR value <= 100
    )
);

-- Promotion uses: one row per order a promotion is applied to (BR-PROMO-03).
CREATE TABLE IF NOT EXISTS promotion_uses (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    promotion_id BIGINT NOT NULL REFERENCES promotions(id) ON DELETE CASCADE,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    customer_id BIGINT REFERENCES customers(id) ON DELETE SET NULL,
    used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (order_id)
);

CREATE INDEX IF NOT EXISTS promotions_code_idx ON promotions(code);
CREATE INDEX IF NOT EXISTS promotions_active_idx ON promotions(is_active, starts_at, ends_at);
CREATE INDEX IF NOT EXISTS promotion_uses_promotion_idx ON promotion_uses(promotion_id);
CREATE INDEX IF NOT EXISTS promotion_uses_order_idx ON promotion_uses(order_id);
CREATE INDEX IF NOT EXISTS promotion_uses_customer_idx ON promotion_uses(customer_id);

-- Expenses (BR-EXP-01..03).
CREATE TABLE IF NOT EXISTS expenses (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    date DATE NOT NULL,
    category TEXT NOT NULL,
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    description TEXT NOT NULL,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT expenses_category_not_blank CHECK (length(trim(category)) > 0),
    CONSTRAINT expenses_description_not_blank CHECK (length(trim(description)) > 0)
);

CREATE INDEX IF NOT EXISTS expenses_date_idx ON expenses(date);
CREATE INDEX IF NOT EXISTS expenses_category_idx ON expenses(category);

-- Audit log (BR-AUD-01/02).
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity TEXT NOT NULL,
    entity_id BIGINT,
    before_summary TEXT NOT NULL DEFAULT '',
    after_summary TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT audit_logs_action_not_blank CHECK (length(trim(action)) > 0),
    CONSTRAINT audit_logs_entity_not_blank CHECK (length(trim(entity)) > 0)
);

CREATE INDEX IF NOT EXISTS audit_logs_actor_idx ON audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS audit_logs_created_at_idx ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON audit_logs(entity, entity_id);

-- Employee profile fields on users (BR-EMP-01..06). phone already exists.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS position TEXT NOT NULL DEFAULT '';
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS hire_date DATE;

-- Add promotion code + discount fields to orders for server-side discount application.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS promotion_code TEXT;
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS promotion_discount NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (promotion_discount >= 0);

-- +goose Down
ALTER TABLE orders
    DROP COLUMN IF EXISTS promotion_discount;
ALTER TABLE orders
    DROP COLUMN IF EXISTS promotion_code;

ALTER TABLE users
    DROP COLUMN IF EXISTS hire_date;
ALTER TABLE users
    DROP COLUMN IF EXISTS position;

DROP INDEX IF EXISTS audit_logs_entity_idx;
DROP INDEX IF EXISTS audit_logs_created_at_idx;
DROP INDEX IF EXISTS audit_logs_actor_idx;
DROP TABLE IF EXISTS audit_logs;

DROP INDEX IF EXISTS expenses_category_idx;
DROP INDEX IF EXISTS expenses_date_idx;
DROP TABLE IF EXISTS expenses;

DROP INDEX IF EXISTS promotion_uses_customer_idx;
DROP INDEX IF EXISTS promotion_uses_order_idx;
DROP INDEX IF EXISTS promotion_uses_promotion_idx;
DROP INDEX IF EXISTS promotions_active_idx;
DROP INDEX IF EXISTS promotions_code_idx;
DROP TABLE IF EXISTS promotion_uses;
DROP TABLE IF EXISTS promotions;

DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'admin'
  AND p.code IN (
      'promotion.manage', 'promotion.apply', 'promotion.read',
      'expense.manage', 'customer.read'
  );
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name IN ('cashier', 'customer')
  AND p.code IN ('promotion.apply', 'promotion.read', 'customer.read');
DELETE FROM permissions WHERE code IN (
    'promotion.manage', 'promotion.apply', 'promotion.read',
    'expense.manage', 'customer.read'
);
