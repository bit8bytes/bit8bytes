-- +goose Up
CREATE TABLE stages (
    id       TEXT PRIMARY KEY,
    name     TEXT    NOT NULL UNIQUE,
    position INTEGER NOT NULL
);

-- +goose Down
DROP TABLE stages;
