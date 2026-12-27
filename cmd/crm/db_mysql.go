//go:build mysql

package main

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/bit8bytes/bit8bytes/internal/database/mariadb"
)

func newDB(ctx context.Context, dsn string) (*sql.DB, error) {
	return mariadb.New(ctx, dsn)
}

func migrateDB(ctx context.Context, db *sql.DB, migrations fs.FS) (int64, error) {
	return mariadb.Up(ctx, db, migrations)
}
