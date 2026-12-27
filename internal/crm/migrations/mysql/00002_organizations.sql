-- +goose Up
CREATE TABLE organizations (
    id         VARCHAR(36)  NOT NULL,
    name       VARCHAR(255) NOT NULL,
    parent_id  VARCHAR(36),
    created_at BIGINT       NOT NULL,
    updated_at BIGINT       NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT fk_organizations_parent FOREIGN KEY (parent_id) REFERENCES organizations (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE organizations;
