// Package mariadb provides a MariaDB/MySQL driver implementation.
package mariadb

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	"github.com/bit8bytes/bit8bytes/internal/database"
	"github.com/go-sql-driver/mysql"
)

func init() {
	database.NormalizeError = normalizeError
}

// Up applies all pending MySQL migrations from migrations to db.
// migrations must contain a "mysql" subdirectory with the migration files.
func Up(ctx context.Context, db *sql.DB, migrations fs.FS) (int64, error) {
	sub, err := fs.Sub(migrations, "mysql")
	if err != nil {
		return 0, fmt.Errorf("could not scope migrations to mysql: %w", err)
	}
	version, err := database.Migrate(ctx, db, sub, "mysql")
	if err != nil {
		return 0, fmt.Errorf("mysql migration: %w", err)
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

// New opens and returns an active MariaDB/MySQL connection pool for dsn.
// dsn must be a valid DSN in the form user:pass@tcp(host:port)/dbname?parseTime=true.
//
// Defaults: MaxOpenConns=25, MaxIdleConns=25, ConnMaxIdleTime=15m.
func New(ctx context.Context, dsn string, opts ...Option) (*sql.DB, error) {
	cfg := &dbConfig{
		maxOpenConns:    25,
		maxIdleConns:    25,
		connMaxIdleTime: 15 * time.Minute,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	db, err := sql.Open("mysql", dsn)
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
	var mysqlErr *mysql.MySQLError
	if ok := isMySQL(err, &mysqlErr); ok {
		switch mysqlErr.Number {
		case 1062: // ER_DUP_ENTRY
			return database.ErrUniqueConstraint
		case 1557, 1586: // ER_DUP_UNIQUE / ER_DUP_ENTRY_WITH_KEY_NAME
			return database.ErrPrimaryKeyConstraint
		case 1216, 1217, 1451, 1452: // FK constraint errors
			return database.ErrForeignKeyViolation
		}
	}
	return err
}

func isMySQL(err error, target **mysql.MySQLError) bool {
	if err == nil {
		return false
	}
	if me, ok := err.(*mysql.MySQLError); ok {
		*target = me
		return true
	}
	return false
}
