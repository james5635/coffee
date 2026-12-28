-- name: CreateChat :one
INSERT INTO chats (user_id, title)
VALUES ($1, $2)
RETURNING *;

-- name: GetChatByID :one
SELECT * FROM chats
WHERE id = $1;

-- name: ListChatsByUser :many
SELECT * FROM chats
WHERE user_id = $1
ORDER BY updated_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: UpdateChatTitle :one
UPDATE chats
SET title = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: TouchChat :one
UPDATE chats
SET updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteChat :execrows
DELETE FROM chats
WHERE id = $1;

-- name: InsertChatMessage :one
INSERT INTO chat_messages (chat_id, role, parts)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListChatMessages :many
SELECT * FROM chat_messages
WHERE chat_id = $1
ORDER BY id ASC;

-- name: CountChatMessages :one
SELECT count(*) FROM chat_messages
WHERE chat_id = $1;
