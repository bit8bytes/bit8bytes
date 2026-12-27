-- name: UpsertStage :exec
INSERT INTO stages (id, name, position) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE position = VALUES(position);

-- name: ListStages :many
SELECT * FROM stages ORDER BY position;
