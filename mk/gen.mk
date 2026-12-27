## gen/sqlc/sqlite: generate SQLite source code from SQL for all packages
.PHONY: gen/sqlc/sqlite
gen/sqlc/sqlite:
	rm -rf internal/client/queries/gen internal/organization/queries/gen
	sqlc generate -f internal/client/sqlc.sqlite.yml
	sqlc generate -f internal/organization/sqlc.sqlite.yml

## gen/sqlc/mysql: generate MySQL source code from SQL for all packages
.PHONY: gen/sqlc/mysql
gen/sqlc/mysql:
	rm -rf internal/client/queries/gen internal/organization/queries/gen
	sqlc generate -f internal/client/sqlc.mysql.yml
	sqlc generate -f internal/organization/sqlc.mysql.yml

## gen/sqlc: generate source code from SQL (defaults to sqlite)
.PHONY: gen/sqlc
gen/sqlc: gen/sqlc/sqlite
