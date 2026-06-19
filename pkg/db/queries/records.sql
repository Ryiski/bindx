-- name: CreateRecord :one
INSERT INTO records (zone_id, name, type, content, ttl, priority, active, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
RETURNING *;

-- name: GetRecord :one
SELECT * FROM records WHERE id = ?;

-- name: ListRecordsByZone :many
SELECT * FROM records WHERE zone_id = ? ORDER BY name, type;

-- name: UpdateRecord :one
UPDATE records SET name = ?, content = ?, ttl = ?, priority = ?, updated_at = ? WHERE id = ?
RETURNING *;

-- name: DeleteRecord :execrows
DELETE FROM records WHERE id = ?;

-- name: CountRecords :one
SELECT COUNT(*) FROM records WHERE zone_id = ?;
