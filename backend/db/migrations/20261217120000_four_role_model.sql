-- +goose Up
-- Collapse the legacy five roles into the four-role model:
-- admin, cashier, barista, customer (BR-GEN-01).
INSERT INTO roles (name, description) VALUES
    ('admin', 'Full access to shop configuration and operations')
ON CONFLICT (name) DO NOTHING;

-- Users of the removed roles become admins.
INSERT INTO user_roles (user_id, role_id)
SELECT ur.user_id, admin.id
FROM user_roles ur
JOIN roles legacy ON legacy.id = ur.role_id
CROSS JOIN roles admin
WHERE legacy.name IN ('owner_admin', 'manager') AND admin.name = 'admin'
ON CONFLICT (user_id, role_id) DO NOTHING;

DELETE FROM user_roles
WHERE role_id IN (SELECT id FROM roles WHERE name IN ('owner_admin', 'manager'));

-- Admin holds every permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- Read access to operational settings for staff.
INSERT INTO permissions (code, description) VALUES
    ('settings.read', 'View shop settings')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'settings.read'
WHERE r.name IN ('admin', 'cashier', 'barista')
ON CONFLICT DO NOTHING;

DELETE FROM role_permissions
WHERE role_id IN (SELECT id FROM roles WHERE name IN ('owner_admin', 'manager'));

DELETE FROM roles WHERE name IN ('owner_admin', 'manager');

-- +goose Down
INSERT INTO roles (name, description) VALUES
    ('owner_admin', 'Full access to shop configuration and operations'),
    ('manager', 'Daily operations and staff supervision')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.name = 'owner_admin'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT ur.user_id, owner.id
FROM user_roles ur
JOIN roles admin ON admin.id = ur.role_id
CROSS JOIN roles owner
WHERE admin.name = 'admin' AND owner.name = 'owner_admin'
ON CONFLICT (user_id, role_id) DO NOTHING;

DELETE FROM role_permissions
WHERE role_id IN (SELECT id FROM roles WHERE name = 'admin');
DELETE FROM user_roles
WHERE role_id IN (SELECT id FROM roles WHERE name = 'admin');
DELETE FROM roles WHERE name = 'admin';
