// Package db provides the database layer for BindX.
// It wraps database/sql with SQLite as the primary driver.
// Migrations are managed by pkg/db/migrate.
// Atlas is used as a dev tool for generating migration files (see justfile).
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // register pure-Go SQLite driver
)

// DB wraps *sql.DB with BindX-specific helpers.
type DB struct {
	inner *sql.DB
}

// Open opens a database connection.
// Currently only "sqlite" driver is supported.
func Open(driver, path string) (*DB, error) {
	if driver != "sqlite" {
		return nil, fmt.Errorf("unsupported database driver: %s (only sqlite is supported)", driver)
	}

	inner, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	inner.SetMaxOpenConns(1)
	inner.SetConnMaxLifetime(0)
	inner.SetConnMaxIdleTime(5 * time.Minute)

	if err := inner.Ping(); err != nil {
		inner.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return &DB{inner: inner}, nil
}

// Inner returns the underlying *sql.DB.
func (d *DB) Inner() *sql.DB {
	return d.inner
}

// Close closes the database connection.
func (d *DB) Close() error {
	return d.inner.Close()
}
