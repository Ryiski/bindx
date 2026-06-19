-- name: CreateAuditEntry :one
INSERT INTO audit_log (user_id, username, action, resource, resource_id, prev_value, new_value, ip_address, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListAuditLog :many
SELECT * FROM audit_log ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: ListAuditLogByResource :many
SELECT * FROM audit_log WHERE resource = ? AND resource_id = ? ORDER BY id DESC;

-- name: CountAuditLog :one
SELECT COUNT(*) FROM audit_log;
