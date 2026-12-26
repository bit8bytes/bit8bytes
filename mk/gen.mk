## gen/sqlc/client: generate source code from SQL for client
.PHONY: gen/sqlc/client
gen/sqlc/client:
	sqlc generate -f internal/client/sqlc.sqlite.yml

## gen/sqlc/organization: generate source code from SQL for organization
.PHONY: gen/sqlc/organization
gen/sqlc/organization:
	sqlc generate -f internal/organization/sqlc.sqlite.yml

## gen/sqlc: generate source code from SQL for all packages
.PHONY: gen/sqlc
gen/sqlc: gen/sqlc/client gen/sqlc/organization
