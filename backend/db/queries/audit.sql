-- name: CreateAuditLog :one
INSERT INTO audit_logs (actor_id, action, entity, entity_id, before_summary, after_summary)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, actor_id, action, entity, entity_id, before_summary, after_summary, created_at;

-- name: ListAuditLogs :many
SELECT * FROM audit_logs
WHERE (sqlc.narg('entity')::text IS NULL OR entity = sqlc.narg('entity'))
  AND (sqlc.narg('actor_id')::bigint IS NULL OR actor_id = sqlc.narg('actor_id'))
  AND (sqlc.narg('from_ts')::timestamptz IS NULL OR created_at >= sqlc.narg('from_ts'))
  AND (sqlc.narg('to_ts')::timestamptz IS NULL OR created_at < sqlc.narg('to_ts'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('page_size') OFFSET sqlc.arg('page_offset');
