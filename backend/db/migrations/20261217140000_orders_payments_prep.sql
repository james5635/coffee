-- +goose Up
-- Grant customers the payment.accept permission so they can pay for their own
-- orders (permission matrix: Payments = Own for customer; BR-PAY-07).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'payment.accept'
WHERE r.name = 'customer'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND r.name = 'customer'
  AND p.code = 'payment.accept';
