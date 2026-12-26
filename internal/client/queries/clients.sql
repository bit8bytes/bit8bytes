-- name: Insert :one
INSERT INTO clients (id, first_name, middle_name, last_name, email, phone, organization_id, stage_id, notes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: Get :one
SELECT * FROM clients WHERE id = ? LIMIT 1;

-- name: List :many
SELECT clients.id, clients.first_name, clients.middle_name, clients.last_name,
       clients.email, clients.phone, clients.organization_id, clients.stage_id,
       clients.notes, clients.created_at, clients.updated_at,
       stages.name AS stage_name
FROM clients
JOIN stages ON clients.stage_id = stages.id
ORDER BY clients.created_at DESC;

-- name: Update :one
UPDATE clients
SET first_name      = ?,
    middle_name     = ?,
    last_name       = ?,
    email           = ?,
    phone           = ?,
    organization_id = ?,
    stage_id        = ?,
    notes           = ?,
    updated_at      = ?
WHERE id = ?
RETURNING *;

-- name: Delete :exec
DELETE FROM clients WHERE id = ?;
