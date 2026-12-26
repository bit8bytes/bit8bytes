// Package crm embeds the CRM database migrations.
package crm

import (
	"embed"
	"io/fs"
)

//go:embed migrations
var migrationsFS embed.FS

// Migrations is the sub-FS rooted at the migrations directory, as expected by database.Up.
var Migrations, _ = fs.Sub(migrationsFS, "migrations")
