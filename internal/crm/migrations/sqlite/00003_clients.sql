-- +goose Up
CREATE TABLE clients (
    id              TEXT PRIMARY KEY,
    first_name      TEXT    NOT NULL,
    middle_name     TEXT,
    last_name       TEXT    NOT NULL,
    email           TEXT,
    phone           TEXT,
    organization_id TEXT REFERENCES organizations(id),
    stage_id        TEXT NOT NULL REFERENCES stages(id),
    notes           TEXT,
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL
);

-- +goose Down
DROP TABLE clients;
