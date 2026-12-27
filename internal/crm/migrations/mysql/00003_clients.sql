-- +goose Up
CREATE TABLE clients (
    id              VARCHAR(36)  NOT NULL,
    first_name      VARCHAR(255) NOT NULL,
    middle_name     VARCHAR(255),
    last_name       VARCHAR(255) NOT NULL,
    email           VARCHAR(255),
    phone           VARCHAR(50),
    organization_id VARCHAR(36),
    stage_id        VARCHAR(36)  NOT NULL,
    notes           TEXT,
    created_at      BIGINT       NOT NULL,
    updated_at      BIGINT       NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT fk_clients_organization FOREIGN KEY (organization_id) REFERENCES organizations (id),
    CONSTRAINT fk_clients_stage        FOREIGN KEY (stage_id)        REFERENCES stages (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE clients;
