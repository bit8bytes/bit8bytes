//go:build !sqlite && !mariadb

package main

import (
	"context"
	"database/sql"
	"io/fs"
)

func newDB(_ context.Context, _ string) (*sql.DB, error) {
	panic("no database driver selected: build with -tags sqlite or -tags mariadb")
}

func migrateDB(_ context.Context, _ *sql.DB, _ fs.FS) (int64, error) {
	panic("no database driver selected: build with -tags sqlite or -tags mariadb")
}
