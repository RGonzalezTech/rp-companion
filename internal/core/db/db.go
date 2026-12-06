package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open opens a SQLite database at the given path, runs schema migrations,
// and returns a ready *sql.DB. Use ":memory:" for an in-memory database.
func Open(path string) (*sql.DB, error) {
	// Ensure the parent directory exists for file-based databases.
	// SQLite on Linux returns a misleading "out of memory" (SQLITE_CANTOPEN)
	// when the parent directory does not exist.
	if path != ":memory:" {
		parent := filepath.Dir(path)
		if err := os.MkdirAll(parent, 0755); err != nil {
			return nil, fmt.Errorf("ensure data directory %q: %w", parent, err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Enable foreign key enforcement on every connection.
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	// Enable WAL journal mode for better concurrency and durability.
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable WAL journal mode: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}


