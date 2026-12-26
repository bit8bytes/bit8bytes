// Package database provides shared error sentinels, migration helpers, and
// transaction utilities used by driver-specific implementations.
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"uuid"

	"github.com/pressly/goose/v3"
)

var (
	// ErrNotFound is returned when a requested record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrUniqueConstraint is returned when an insert or update violates a unique index.
	ErrUniqueConstraint = errors.New("database has unique constraint violations")
	// ErrPrimaryKeyConstraint is returned when an insert violates a primary key constraint.
	ErrPrimaryKeyConstraint = errors.New("database has primary key constraint violations")
	// ErrForeignKeyViolation is returned when a write violates a foreign key reference.
	ErrForeignKeyViolation = errors.New("database has foreign key violations")
	// ErrLimitExceeded is returned when an operation exceeds a configured row or resource limit.
	ErrLimitExceeded = errors.New("entry limit exceeded")
)

// NormalizeError maps driver-specific errors to package-level sentinels.
// It is set by each driver's init function. The default is a passthrough.
var NormalizeError func(error) error = func(err error) error { return err }

// Migrate applies all pending migrations from migrations to db and returns
// the resulting schema version. migrations must already be scoped to the
// driver-specific subdirectory. dialect is the goose SQL dialect to use.
func Migrate(ctx context.Context, db *sql.DB, migrations fs.FS, dialect string) (version int64, err error) {
	goose.SetBaseFS(migrations)
	goose.SetLogger(goose.NopLogger())

	if err = goose.SetDialect(dialect); err != nil {
		return 0, fmt.Errorf("could not set goose dialect: %w", err)
	}

	if err = goose.UpContext(ctx, db, "."); err != nil {
		return 0, fmt.Errorf("goose migration failed: %w", err)
	}

	if version, err = goose.GetDBVersionContext(ctx, db); err != nil {
		return version, fmt.Errorf("could not get version: %w", err)
	}
	return
}

// NullOf converts a pointer to any int64-backed type to sql.NullInt64.
func NullOf[T ~int64](v *T) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

// NullAs returns a pointer to the value of n as T, or nil if not valid.
func NullAs[T ~int64](n sql.NullInt64) *T {
	if !n.Valid {
		return nil
	}
	v := T(n.Int64)
	return &v
}

// BoolTo converts a bool to its integer representation (1 or 0).
func BoolTo(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// BoolFrom returns true for any non-zero value.
func BoolFrom[T ~int64](i T) bool {
	return i != 0
}

// String returns a pointer to the string value of s, or nil if not valid.
func String(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

// NullString converts a *string to sql.NullString.
func NullString(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}

// NullUUID converts a *uuid.UUID to sql.NullString.
func NullUUID(v *uuid.UUID) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: v.String(), Valid: true}
}

// UUID converts a sql.NullString to *uuid.UUID, or nil if not valid.
func UUID(s sql.NullString) (*uuid.UUID, error) {
	if !s.Valid {
		return nil, nil
	}
	id, err := uuid.Parse(s.String)
	if err != nil {
		return nil, fmt.Errorf("parse uuid: %w", err)
	}
	return &id, nil
}

// Float64 returns a pointer to the float64 value of f, or nil if not valid.
func Float64(f sql.NullFloat64) *float64 {
	if !f.Valid {
		return nil
	}
	v := f.Float64
	return &v
}

// NullFloat64 converts a *float64 to sql.NullFloat64.
func NullFloat64(v *float64) sql.NullFloat64 {
	if v == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *v, Valid: true}
}
