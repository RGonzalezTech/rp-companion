package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open opens a SQLite database at the given path, runs schema migrations,
// and returns a ready *sql.DB. Use ":memory:" for an in-memory database.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Enable foreign key enforcement on every connection.
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS characters (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		race TEXT NOT NULL,
		class TEXT NOT NULL,
		backstory TEXT DEFAULT '',
		notes TEXT DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS voice_examples (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		before_text TEXT NOT NULL,
		after_text TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS quick_phrases (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		label TEXT NOT NULL,
		phrase TEXT NOT NULL,
		sort_order INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS translations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER REFERENCES characters(id) ON DELETE SET NULL,
		original_text TEXT NOT NULL,
		translated_text TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("run schema: %w", err)
	}

	return nil
}
