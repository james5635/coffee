-- name: CreateExpense :one
INSERT INTO expenses (date, category, amount, description, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, date, category, amount, description, created_by, created_at, updated_at;

-- name: GetExpenseByID :one
SELECT id, date, category, amount, description, created_by, created_at, updated_at
FROM expenses
WHERE id = $1;

-- name: ListExpenses :many
SELECT id, date, category, amount, description, created_by, created_at, updated_at
FROM expenses
WHERE (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('start_date')::date IS NULL OR date >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::date IS NULL OR date <= sqlc.narg('end_date'))
ORDER BY date DESC, id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');

-- name: UpdateExpense :one
UPDATE expenses
SET date = $2, category = $3, amount = $4, description = $5, updated_at = now()
WHERE id = $1
RETURNING id, date, category, amount, description, created_by, created_at, updated_at;

-- name: DeleteExpense :exec
DELETE FROM expenses
WHERE id = $1;
