-- name: ListEmployees :many
SELECT u.id, u.email, u.password_hash, u.display_name, u.phone, u.position, u.hire_date,
       u.is_active, u.created_at, u.updated_at,
       r.name AS role_name
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE r.name IN ('admin', 'cashier', 'barista')
ORDER BY u.display_name, u.id;

-- name: GetEmployeeByID :one
SELECT u.id, u.email, u.password_hash, u.display_name, u.phone, u.position, u.hire_date,
       u.is_active, u.created_at, u.updated_at,
       r.name AS role_name
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE u.id = $1 AND r.name IN ('admin', 'cashier', 'barista');

-- name: SetEmployeeActive :exec
UPDATE users
SET is_active = $2, updated_at = now()
WHERE id = $1;

-- name: UpdateEmployeeProfile :one
UPDATE users
SET display_name = $2, phone = $3, position = $4, hire_date = $5, is_active = $6, updated_at = now()
WHERE id = $1
RETURNING id, email, password_hash, display_name, phone, position, hire_date,
          is_active, created_at, updated_at;

-- name: LockActiveAdmins :many
-- Serializes any operation that could remove the last active admin.
SELECT u.id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE r.name = 'admin' AND u.is_active
ORDER BY u.id
FOR UPDATE OF u;

-- name: CountActiveAdmins :one
SELECT COUNT(*)::int AS active_admins
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE r.name = 'admin' AND u.is_active;

-- name: RevokeAllRefreshTokensForUser :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;
