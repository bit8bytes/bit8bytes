//go:build !postgres

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Migrate applies all pending SQLite migrations from migrations to db.
// migrations must contain a "sqlite" subdirectory with the migration files.
func Up(ctx context.Context, db *sql.DB, migrations fs.FS) (int64, error) {
	sub, err := fs.Sub(migrations, "sqlite")
	if err != nil {
		return 0, fmt.Errorf("could not scope migrations to sqlite: %w", err)
	}
	return up(ctx, db, sub, "sqlite")
}

// Option configures the connection pool or startup checks applied by [New].
type Option func(*dbConfig)

type dbConfig struct {
	maxOpenConns      int
	maxIdleConns      int
	connMaxIdleTime   time.Duration
	integrityCheck    bool
	foreignKeyCheck   bool
	verifyJournalMode bool
	optimize          bool
}

// WithMaxOpenConns sets the maximum number of open connections.
func WithMaxOpenConns(n int) Option { return func(c *dbConfig) { c.maxOpenConns = n } }

// WithMaxIdleConns sets the maximum number of idle connections.
func WithMaxIdleConns(n int) Option { return func(c *dbConfig) { c.maxIdleConns = n } }

// WithConnMaxIdleTime sets how long a connection may be idle before being closed.
func WithConnMaxIdleTime(d time.Duration) Option {
	return func(c *dbConfig) { c.connMaxIdleTime = d }
}

// WithIntegrityCheck enables a full database integrity check on open.
func WithIntegrityCheck() Option { return func(c *dbConfig) { c.integrityCheck = true } }

// WithForeignKeyCheck verifies there are no foreign-key violations on open.
func WithForeignKeyCheck() Option { return func(c *dbConfig) { c.foreignKeyCheck = true } }

// WithJournalModeVerification checks that the active journal mode matches
// what the DSN requested (WAL for file databases, memory for :memory:).
func WithJournalModeVerification() Option {
	return func(c *dbConfig) { c.verifyJournalMode = true }
}

// WithOptimize runs PRAGMA optimize on open to keep query-planner statistics
// up to date without a full ANALYZE.
func WithOptimize() Option { return func(c *dbConfig) { c.optimize = true } }

// New opens and returns an active SQLite connection pool for dsn.
// dsn must be a fully-formed SQLite URI (e.g. built by the caller with
// per-connection PRAGMAs embedded as query parameters).
//
// Defaults: MaxOpenConns=5, MaxIdleConns=5 (equal to MaxOpenConns so the pool
// never closes and reopens connections, which would re-run all URI PRAGMAs on
// each new connection), ConnMaxIdleTime=1h (releases file handles during
// dormant periods without thrashing on reconnects during brief quiet spells).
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

	if cfg.integrityCheck {
		if err := integrityCheck(ctx, db); err != nil {
			return nil, err
		}
	}

	if cfg.foreignKeyCheck {
		if err := foreignKeyCheck(ctx, db); err != nil {
			return nil, err
		}
	}

	if cfg.verifyJournalMode {
		expectedMode := "wal"
		if strings.Contains(dsn, ":memory:") {
			expectedMode = "memory"
		}
		if err := verifyJournalMode(ctx, expectedMode, db); err != nil {
			return nil, err
		}
	}

	if cfg.optimize {
		if err := optimize(ctx, db); err != nil {
			return nil, err
		}
	}

	return db, nil
}

func foreignKeyCheck(ctx context.Context, db *sql.DB) (retErr error) {
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check;")
	if err != nil {
		return fmt.Errorf("foreign key query failed: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil && retErr == nil {
			retErr = fmt.Errorf("foreign key check close: %w", err)
		}
	}()

	hasViolation := rows.Next()
	rowsErr := rows.Err()

	if hasViolation {
		return ErrForeignKeyViolation
	}

	if rowsErr != nil {
		return fmt.Errorf("foreign key check: %w", rowsErr)
	}

	return nil
}

func integrityCheck(ctx context.Context, db *sql.DB) error {
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check;").Scan(&integrity); err != nil {
		return fmt.Errorf("integrity check query failed: %w", err)
	}

	if integrity != "ok" {
		return fmt.Errorf("integrity check failed: %s", integrity)
	}

	return nil
}

func verifyJournalMode(ctx context.Context, mode string, db *sql.DB) error {
	var journalMode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		return fmt.Errorf("journal mode query failed: %w", err)
	}

	if journalMode != mode {
		return fmt.Errorf("expected journal_mode=%s, got %s", mode, journalMode)
	}

	return nil
}

func optimize(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "PRAGMA optimize=0x10002;")
	if err != nil {
		return fmt.Errorf("could not optimize: %w", err)
	}
	return nil
}

// NormalizeError maps driver-specific SQLite errors to package-level sentinels.
// SQLITE_CONSTRAINT_UNIQUE returns [ErrUniqueConstraint];
// SQLITE_CONSTRAINT_PRIMARYKEY returns [ErrPrimaryKeyConstraint];
// SQLITE_CONSTRAINT_FOREIGNKEY returns [ErrForeignKeyViolation].
// All other errors are returned unchanged.
func NormalizeError(err error) error {
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		switch sqliteErr.Code() {
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
			return ErrUniqueConstraint
		case sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
			return ErrPrimaryKeyConstraint
		case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
			return ErrForeignKeyViolation
		case sqlite3.SQLITE_CONSTRAINT_TRIGGER:
			// SQLite enforces some FK constraints via triggers; in that case the
			// driver reports SQLITE_CONSTRAINT_TRIGGER instead of
			// SQLITE_CONSTRAINT_FOREIGNKEY.
			if strings.Contains(sqliteErr.Error(), "FOREIGN KEY") {
				return ErrForeignKeyViolation
			}
		}
	}
	return err
}
