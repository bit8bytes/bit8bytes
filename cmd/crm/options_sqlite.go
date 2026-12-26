//go:build !postgres

package main

const (
	dsnDefault = ":memory:"
	dsnUsage   = "sqlite DSN (':memory:' or 'file:/path/to/db.sqlite')"
)
