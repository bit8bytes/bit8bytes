MARIADB_DIR := $(CURDIR)/.mariadb

## db/start/mariadb: start the local MariaDB server (initializes data dir on first run)
.PHONY: db/start/mariadb
db/start/mariadb:
	MARIADB_DIR=$(MARIADB_DIR) bash scripts/db-start-mariadb.sh

## db/stop/mariadb: stop the local MariaDB server
.PHONY: db/stop/mariadb
db/stop/mariadb:
	mariadb-admin --socket=$(MARIADB_DIR)/mysql.sock -u root shutdown

## run/www: run the web application with live reload
.PHONY: run/www
run/www:
	reflex -s -r '\.(go|tmpl|js|css|svg|tmpl)$$' -- go run ./cmd/www server

## run/crm: run the CRM application with live reload (CRM_DRIVER=sqlite|mysql, default from .env)
.PHONY: run/crm
run/crm: gen/sqlc/$(CRM_DRIVER)
ifeq ($(CRM_DRIVER),mysql)
	MARIADB_DIR=$(MARIADB_DIR) bash scripts/db-start-mariadb.sh
endif
	reflex -s -r '\.go$$' -- go run -tags $(CRM_DRIVER) ./cmd/crm server -db-dsn '$(CRM_DSN)'
