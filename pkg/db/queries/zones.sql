-- name: CreateZone :one
INSERT INTO zones (name, type, config, active, created_at, updated_at)
VALUES (?, ?, ?, 1, ?, ?)
RETURNING *;

-- name: GetZone :one
SELECT * FROM zones WHERE id = ?;

-- name: GetZoneByName :one
SELECT * FROM zones WHERE name = ?;

-- name: ListZones :many
SELECT * FROM zones ORDER BY name;

-- name: UpdateZone :one
UPDATE zones SET type = ?, config = ?, updated_at = ? WHERE id = ?
RETURNING *;

-- name: DeleteZone :execrows
DELETE FROM zones WHERE id = ?;

-- name: CountZones :one
SELECT COUNT(*) FROM zones;
