-- name: ListCustomers :many
SELECT c.id, c.user_id, c.display_name, c.email, c.phone, c.created_at
FROM customers c
LEFT JOIN users u ON u.id = c.user_id
WHERE (sqlc.narg('q')::text IS NULL OR c.display_name ILIKE '%' || sqlc.narg('q') || '%'
                                OR c.email ILIKE '%' || sqlc.narg('q') || '%')
ORDER BY c.display_name, c.id
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');

-- name: GetCustomerByID :one
SELECT c.id, c.user_id, c.display_name, c.email, c.phone, c.created_at
FROM customers c
WHERE c.id = $1;

-- name: AnonymizeCustomer :one
UPDATE customers
SET display_name = 'deleted customer',
    email = NULL,
    phone = NULL
WHERE id = $1
RETURNING id, user_id, display_name, email, phone, created_at;

-- name: UpdateCustomerProfile :one
UPDATE customers
SET display_name = $2, phone = $3
WHERE id = $1
RETURNING id, user_id, display_name, email, phone, created_at;

-- name: AnonymizeCustomerUser :exec
UPDATE users
SET is_active = FALSE,
    email = 'deleted-' || users.id || '@invalid.local',
    display_name = 'deleted customer',
    phone = NULL,
    updated_at = now()
WHERE users.id = (SELECT user_id FROM customers WHERE customers.id = $1);

-- name: RevokeCustomerUserTokens :exec
UPDATE refresh_tokens SET revoked_at = now()
WHERE refresh_tokens.user_id = (SELECT customers.user_id FROM customers WHERE customers.id = $1)
  AND revoked_at IS NULL;
