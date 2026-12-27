-- name: UpsertStage :exec
INSERT INTO stages (id, name, position) VALUES (?, ?, ?)
ON CONFLICT(name) DO UPDATE SET position = excluded.position;

-- name: ListStages :many
SELECT * FROM stages ORDER BY position;
