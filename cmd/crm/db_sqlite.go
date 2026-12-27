//go:build sqlite

package main

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/bit8bytes/bit8bytes/internal/database/sqlite"
)

func newDB(ctx context.Context, dsn string) (*sql.DB, error) {
	return sqlite.New(ctx, dsn)
}

func migrateDB(ctx context.Context, db *sql.DB, migrations fs.FS) (int64, error) {
	return sqlite.Up(ctx, db, migrations)
}
