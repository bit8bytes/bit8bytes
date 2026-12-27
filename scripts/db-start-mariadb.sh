#!/usr/bin/env bash
set -euo pipefail

MARIADB_DIR="${MARIADB_DIR:-$(pwd)/.mariadb}"
MARIADB_PORT="${MARIADB_PORT:-3306}"
MARIADB_DB="${MARIADB_DB:-crm}"
MARIADB_USER="${MARIADB_USER:-crm}"
MARIADB_PASSWORD="${MARIADB_PASSWORD:-crm}"

SOCK="${MARIADB_DIR}/mysql.sock"
PID="${MARIADB_DIR}/mysql.pid"
LOG="${MARIADB_DIR}/mysql.log"

if mariadb-admin --socket="$SOCK" -u root ping --silent 2>/dev/null; then
    echo "MariaDB already running."
    exit 0
fi

if [ ! -d "$MARIADB_DIR" ]; then
    mariadb-install-db --datadir="$MARIADB_DIR" \
        --auth-root-authentication-method=normal \
        --skip-test-db
fi

mariadbd --datadir="$MARIADB_DIR" --socket="$SOCK" --pid-file="$PID" \
    --port="$MARIADB_PORT" 2>>"$LOG" &

timeout=30
elapsed=0
until mariadb-admin --socket="$SOCK" -u root ping --silent 2>/dev/null; do
    sleep 0.5
    elapsed=$((elapsed + 1))
    if [ "$elapsed" -ge "$((timeout * 2))" ]; then
        echo "MariaDB failed to start after ${timeout}s. See ${LOG}." >&2
        exit 1
    fi
done

mariadb --socket="$SOCK" -u root <<SQL
CREATE DATABASE IF NOT EXISTS \`${MARIADB_DB}\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS '${MARIADB_USER}'@'localhost' IDENTIFIED BY '${MARIADB_PASSWORD}';
GRANT ALL ON \`${MARIADB_DB}\`.* TO '${MARIADB_USER}'@'localhost';
SQL

echo "MariaDB ready."
