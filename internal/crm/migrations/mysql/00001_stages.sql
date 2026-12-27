-- +goose Up
CREATE TABLE stages (
    id       VARCHAR(36)  NOT NULL,
    name     VARCHAR(255) NOT NULL,
    position INT          NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_stages_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE stages;
