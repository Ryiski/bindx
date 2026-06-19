// Package migrate provides an embedded SQL migration runner for BindX.
// Migration files are embedded from the /migrations directory and executed
// in filename order on application startup. SHA-256 checksums prevent
// silent schema drift on already-applied migrations.
package migrate

import (
	"crypto/sha256"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"time"
)

// FS embeds all SQL migration files from the migrations directory.
//
//go:embed migrations/*
var FS embed.FS

// Run executes all pending SQL migration files in filename order.
// For already-applied migrations, the current file checksum is compared
// against the stored checksum; a mismatch causes a fatal integrity error.
func Run(db *sql.DB) error {
	if err := ensureTrackingTable(db); err != nil {
		return fmt.Errorf("ensuring tracking table: %w", err)
	}

	applied, err := getApplied(db)
	if err != nil {
		return fmt.Errorf("reading applied migrations: %w", err)
	}

	files, err := fs.ReadDir(FS, "migrations")
	if err != nil {
		return fmt.Errorf("reading migration files: %w", err)
	}

	var sqlFiles []string
	for _, f := range files {
		if f.IsDir() || !isSQL(f.Name()) {
			continue
		}
		sqlFiles = append(sqlFiles, f.Name())
	}
	sort.Strings(sqlFiles)

	for _, name := range sqlFiles {
		content, err := FS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", name, err)
		}

		currentChecksum := sha256Hex(content)

		if storedChecksum, ok := applied[name]; ok {
			if storedChecksum != currentChecksum {
				return fmt.Errorf(
					"migration integrity error: %s checksum mismatch (stored: %s, current: %s) — the migration file has been modified since it was applied",
					name, storedChecksum[:16], currentChecksum[:16],
				)
			}
			continue
		}

		if err := executeMigration(db, name, string(content), currentChecksum); err != nil {
			return err
		}

	}

	return nil
}

func executeMigration(db *sql.DB, name, sqlContent, checksum string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("beginning transaction for %s: %w", name, err)
	}

	if _, err := tx.Exec(sqlContent); err != nil {
		tx.Rollback()
		return fmt.Errorf("executing migration %s: %w", name, err)
	}

	if _, err := tx.Exec(
		`INSERT INTO _migrations (filename, checksum, applied_at) VALUES (?, ?, ?)`,
		name, checksum, time.Now().UTC(),
	); err != nil {
		tx.Rollback()
		return fmt.Errorf("recording migration %s: %w", name, err)
	}

	return tx.Commit()
}

func ensureTrackingTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS _migrations (
			filename   TEXT PRIMARY KEY,
			checksum   TEXT NOT NULL DEFAULT '',
			applied_at TEXT NOT NULL
		)
	`)
	return err
}

func getApplied(db *sql.DB) (map[string]string, error) {
	rows, err := db.Query(`SELECT filename, checksum FROM _migrations`)
	if err != nil {
		return map[string]string{}, nil
	}
	defer rows.Close()

	applied := make(map[string]string)
	for rows.Next() {
		var name, checksum string
		if err := rows.Scan(&name, &checksum); err != nil {
			return nil, err
		}
		applied[name] = checksum
	}
	return applied, rows.Err()
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h)
}

func isSQL(name string) bool {
	return len(name) > 4 && name[len(name)-4:] == ".sql"
}
