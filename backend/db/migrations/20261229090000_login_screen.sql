-- +goose Up
-- Login-screen backdrop images (BR-MEDIA-05): admins upload photos shown
-- full-screen behind the sign-in panel. At most one image is active; the
-- active image is publicly readable, all management is admin-only and audited.
CREATE TABLE login_screen_images (
    id         BIGSERIAL PRIMARY KEY,
    image_url  TEXT NOT NULL,
    alt_text   TEXT NOT NULL DEFAULT '',
    is_active  BOOLEAN NOT NULL DEFAULT FALSE,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Exactly one active login-screen image at a time.
CREATE UNIQUE INDEX login_screen_images_one_active
    ON login_screen_images (is_active) WHERE is_active;

INSERT INTO permissions (code, description) VALUES
    ('login_screen.manage', 'Manage login-screen backdrop images')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code = 'login_screen.manage'
WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
USING roles r, permissions p
WHERE role_permissions.role_id = r.id
  AND role_permissions.permission_id = p.id
  AND p.code = 'login_screen.manage';

DELETE FROM permissions WHERE code = 'login_screen.manage';

DROP TABLE login_screen_images;
