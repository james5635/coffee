-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, phone)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE users
SET display_name = $2, phone = $3, updated_at = now()
WHERE id = $1
RETURNING *;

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

-- name: RemoveAllRolesFromUser :exec
DELETE FROM user_roles
WHERE user_id = $1;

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

-- name: UpdateUserPassword :one
UPDATE users
SET password_hash = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListUsers :many
SELECT u.id, u.email, u.display_name, u.phone, u.position, u.hire_date,
       u.is_active, u.created_at, u.updated_at,
       COALESCE(r.name, '') AS role_name
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE (sqlc.narg('q')::text IS NULL OR u.email ILIKE '%' || sqlc.narg('q') || '%'
       OR u.display_name ILIKE '%' || sqlc.narg('q') || '%')
ORDER BY u.id
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');

-- name: ListRoles :many
SELECT * FROM roles ORDER BY name;
