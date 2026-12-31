-- name: ListLoginScreenImages :many
SELECT * FROM login_screen_images
ORDER BY is_active DESC, created_at DESC, id DESC;

-- name: GetActiveLoginScreenImage :one
SELECT * FROM login_screen_images
WHERE is_active
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: GetLoginScreenImageByID :one
SELECT * FROM login_screen_images
WHERE id = $1;

-- name: CreateLoginScreenImage :one
INSERT INTO login_screen_images (image_url, alt_text, is_active, created_by)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: SetActiveLoginScreenImage :one
-- Activates exactly one image: every row's flag is set from the target id, so
-- the at-most-one-active invariant holds in a single statement.
UPDATE login_screen_images
SET is_active = (id = $1), updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteLoginScreenImage :execrows
DELETE FROM login_screen_images
WHERE id = $1;
