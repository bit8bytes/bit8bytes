# CRM Entity Relationship Diagram

```mermaid
erDiagram
    stages {
        int     id         PK
        text    name       "NOT NULL UNIQUE"
        int     position   "NOT NULL"
    }

    organizations {
        text    id          PK
        text    name        "NOT NULL"
        text    parent_id   FK
        int     created_at  "NOT NULL"
        int     updated_at  "NOT NULL"
    }

    clients {
        text     id               PK
        text     first_name       "NOT NULL"
        text     last_name        "NOT NULL"
        text     email
        text     phone
        text     organization_id  FK
        text     stage_id         FK
        text     notes
        int      created_at       "NOT NULL"
        int      updated_at       "NOT NULL"
    }

    stages        ||--o{ clients       : "has"
    organizations ||--o{ clients       : "belongs to"
    organizations ||--o{ organizations : "parent of"
```
