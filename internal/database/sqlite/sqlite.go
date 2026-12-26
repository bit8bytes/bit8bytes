// Package sqlite provides a SQLite driver implementation using modernc.org/sqlite.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/bit8bytes/bit8bytes/internal/database"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func init() {
	database.NormalizeError = normalizeError
}

// Up applies all pending SQLite migrations from migrations to db.
// migrations must contain a "sqlite" subdirectory with the migration files.
func Up(ctx context.Context, db *sql.DB, migrations fs.FS) (int64, error) {
	sub, err := fs.Sub(migrations, "sqlite")
	if err != nil {
		return 0, fmt.Errorf("could not scope migrations to sqlite: %w", err)
	}
	version, err := database.Migrate(ctx, db, sub, "sqlite")
	if err != nil {
		return 0, fmt.Errorf("sqlite migration: %w", err)
	}
	return version, nil
}

// Option configures the connection pool applied by [New].
type Option func(*dbConfig)

type dbConfig struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxIdleTime time.Duration
}

// WithMaxOpenConns sets the maximum number of open connections.
func WithMaxOpenConns(n int) Option { return func(c *dbConfig) { c.maxOpenConns = n } }

// WithMaxIdleConns sets the maximum number of idle connections.
func WithMaxIdleConns(n int) Option { return func(c *dbConfig) { c.maxIdleConns = n } }

// WithConnMaxIdleTime sets how long a connection may be idle before being closed.
func WithConnMaxIdleTime(d time.Duration) Option {
	return func(c *dbConfig) { c.connMaxIdleTime = d }
}

// New opens and returns an active SQLite connection pool for dsn.
// dsn must be a fully-formed SQLite URI (e.g. built by the caller with
// per-connection PRAGMAs embedded as query parameters).
//
// Defaults: MaxOpenConns=5, MaxIdleConns=5, ConnMaxIdleTime=1h.
func New(ctx context.Context, dsn string, opts ...Option) (*sql.DB, error) {
	cfg := &dbConfig{
		maxOpenConns:    5,
		maxIdleConns:    5,
		connMaxIdleTime: time.Hour,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("could not open db: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("cannot open database at %q (use -db-dsn or DB_DSN): %w", dsn, err)
	}

	db.SetMaxOpenConns(cfg.maxOpenConns)
	db.SetMaxIdleConns(cfg.maxIdleConns)
	db.SetConnMaxIdleTime(cfg.connMaxIdleTime)

	return db, nil
}

func normalizeError(err error) error {
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		switch sqliteErr.Code() {
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
			return database.ErrUniqueConstraint
		case sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
			return database.ErrPrimaryKeyConstraint
		case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
			return database.ErrForeignKeyViolation
		case sqlite3.SQLITE_CONSTRAINT_TRIGGER:
			if strings.Contains(sqliteErr.Error(), "FOREIGN KEY") {
				return database.ErrForeignKeyViolation
			}
		}
	}
	return err
}
