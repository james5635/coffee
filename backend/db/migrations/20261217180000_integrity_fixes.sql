-- +goose Up
-- Integrity fixes enforced at the database level.

-- BR-GEN-02: each user has exactly one role (at most one assignment row).
CREATE UNIQUE INDEX IF NOT EXISTS user_roles_user_unique ON user_roles(user_id);

-- BR-EMP-02: email uniqueness is case-insensitive.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_unique ON users(lower(email));

-- BR-PAY-04: external references are unique per payment so retries are
-- idempotent. Historical rows may share a reference; give duplicates a
-- stable suffix before enforcing uniqueness.
UPDATE payments
SET external_reference = external_reference || '-dedup-' || payments.id
WHERE payments.external_reference IS NOT NULL
  AND payments.id IN (
      SELECT ranked.id FROM (
          SELECT id, row_number() OVER (PARTITION BY external_reference ORDER BY id) AS rn
          FROM payments
          WHERE external_reference IS NOT NULL
      ) ranked
      WHERE ranked.rn > 1
  );

CREATE UNIQUE INDEX IF NOT EXISTS payments_external_reference_unique
    ON payments(external_reference)
    WHERE external_reference IS NOT NULL;

-- Cashiers can view active promotions (needed by the POS) in addition to
-- applying them.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'promotion.read'
WHERE r.name = 'cashier'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'cashier'
  AND p.code = 'promotion.read';
DROP INDEX IF EXISTS payments_external_reference_unique;
DROP INDEX IF EXISTS users_email_lower_unique;
DROP INDEX IF EXISTS user_roles_user_unique;
