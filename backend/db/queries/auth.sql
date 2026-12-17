-- name: GetUserByID :one
SELECT id, email, password_hash, display_name, phone, is_active, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, display_name, phone, is_active, created_at, updated_at
FROM users
WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, phone)
VALUES ($1, $2, $3, $4)
RETURNING id, email, password_hash, display_name, phone, is_active, created_at, updated_at;

-- name: UpdateUserProfile :one
UPDATE users
SET display_name = $2, phone = $3, updated_at = now()
WHERE id = $1
RETURNING id, email, password_hash, display_name, phone, is_active, created_at, updated_at;

-- name: SetUserActive :execrows
UPDATE users
SET is_active = $2, updated_at = now()
WHERE id = $1;

-- name: ListUserRoles :many
SELECT r.id, r.name, r.description
FROM roles r
JOIN user_roles ur ON ur.role_id = r.id
WHERE ur.user_id = $1
ORDER BY r.name;

-- name: ListRolePermissions :many
SELECT p.id, p.code, p.description
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = $1
ORDER BY p.code;

-- name: AssignRoleToUser :exec
INSERT INTO user_roles (user_id, role_id)
VALUES ($1, $2)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- name: RemoveRoleFromUser :exec
DELETE FROM user_roles
WHERE user_id = $1 AND role_id = $2;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
FROM refresh_tokens
WHERE token_hash = $1;

-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeRefreshTokenIfActive :execrows
-- Compare-and-swap used by refresh-token rotation: it revokes the presented
-- token only while it is still active. Zero rows affected means the token was
-- already revoked (a replay), so the caller must refuse to mint a new session.
UPDATE refresh_tokens
SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: GetRoleByName :one
SELECT id, name, description
FROM roles
WHERE name = $1;
