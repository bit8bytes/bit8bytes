-- name: InsertOrganization :one
INSERT INTO organizations (id, name, parent_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetOrganization :one
SELECT id, name, parent_id, created_at, updated_at FROM organizations WHERE id = ? LIMIT 1;

-- name: ListOrganizations :many
SELECT id, name, parent_id, created_at, updated_at FROM organizations ORDER BY name ASC;

-- name: UpdateOrganization :one
UPDATE organizations
SET name       = ?,
    parent_id  = ?,
    updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteOrganization :exec
DELETE FROM organizations WHERE id = ?;
