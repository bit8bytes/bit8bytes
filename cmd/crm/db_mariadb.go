//go:build mariadb

package main

import (
	"context"
	"database/sql"
	"io/fs"
)

func newDB(_ context.Context, _ string) (*sql.DB, error) {
	panic("mariadb driver not yet implemented")
}

func migrateDB(_ context.Context, _ *sql.DB, _ fs.FS) (int64, error) {
	panic("mariadb driver not yet implemented")
}
