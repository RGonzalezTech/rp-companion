package db

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestMigrate_FreshDatabase(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	// schema_migrations exists with exactly one row (version 20261205_000000).
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 migration, got %d", count)
	}

	// 4 known tables exist.
	tables := []string{"characters", "voice_examples", "quick_phrases", "translations"}
	for _, name := range tables {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
			t.Fatalf("check table %s: %v", name, err)
		}
		if n != 1 {
			t.Errorf("table %s: expected 1, got %d", name, n)
		}
	}

	// Version() returns the expected timestamp.
	v, err := Version(db)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if v != "20261205_000000" {
		t.Errorf("expected version 20261205_000000, got %s", v)
	}
}

func TestMigrate_IdempotentReopen(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.db"

	db1, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}

	// Verify schema_migrations has exactly one row.
	var count int
	if err := db1.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 migration, got %d", count)
	}

	// Verify the 4 tables exist.
	tables := []string{"characters", "voice_examples", "quick_phrases", "translations"}
	for _, name := range tables {
		var n int
		if err := db1.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
			t.Fatalf("check table %s: %v", name, err)
		}
		if n != 1 {
			t.Errorf("table %s: expected 1, got %d", name, n)
		}
	}
	db1.Close()

	// Re-open — migrations should be idempotent.
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer db2.Close()

	if err := db2.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("schema_migrations after reopen: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 migration after reopen, got %d", count)
	}

	// Tables still exist.
	for _, name := range tables {
		var n int
		if err := db2.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
			t.Fatalf("check table %s after reopen: %v", name, err)
		}
		if n != 1 {
			t.Errorf("table %s after reopen: expected 1, got %d", name, n)
		}
	}
}

func TestMigrate_BootstrapExisting(t *testing.T) {
	// Manually create the 4 tables without a schema_migrations table,
	// simulating a pre-versioned database. Then migrate() should bootstrap
	// the initial version without re-running CREATE TABLE.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		t.Fatalf("pragma foreign_keys: %v", err)
	}

	schema := `
	CREATE TABLE characters (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		race TEXT NOT NULL,
		class TEXT NOT NULL,
		backstory TEXT DEFAULT '',
		notes TEXT DEFAULT ''
	);
	CREATE TABLE voice_examples (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		before_text TEXT NOT NULL,
		after_text TEXT NOT NULL
	);
	CREATE TABLE quick_phrases (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		label TEXT NOT NULL,
		phrase TEXT NOT NULL,
		sort_order INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE translations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		character_id INTEGER REFERENCES characters(id) ON DELETE SET NULL,
		original_text TEXT NOT NULL,
		translated_text TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create tables: %v", err)
	}

	// Insert a character to prove data survives.
	if _, err := db.Exec("INSERT INTO characters (name, race, class) VALUES ('Thrall', 'Orc', 'Shaman')"); err != nil {
		t.Fatalf("insert character: %v", err)
	}

	// Run the migrator directly on this pre-existing DB.
	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// schema_migrations has exactly one row with version 20261205_000000.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 migration, got %d", count)
	}

	var ver string
	if err := db.QueryRow("SELECT version FROM schema_migrations").Scan(&ver); err != nil {
		t.Fatalf("query version: %v", err)
	}
	if ver != "20261205_000000" {
		t.Errorf("expected version 20261205_000000, got %s", ver)
	}

	// Tables still exist.
	tables := []string{"characters", "voice_examples", "quick_phrases", "translations"}
	for _, name := range tables {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
			t.Fatalf("check table %s: %v", name, err)
		}
		if n != 1 {
			t.Errorf("table %s: expected 1, got %d", name, n)
		}
	}

	// Data survived.
	var name string
	if err := db.QueryRow("SELECT name FROM characters WHERE id = 1").Scan(&name); err != nil {
		t.Fatalf("query character: %v", err)
	}
	if name != "Thrall" {
		t.Errorf("expected Thrall, got %s", name)
	}
}

func TestMigrate_PartialFailure(t *testing.T) {
	// Test that a failed migration rolls back cleanly — the good
	// migration's version IS recorded, the bad one is NOT.
	// Does NOT embed a broken SQL file; tests applyMigration directly.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Apply a good migration — succeeds.
	goodSQL := "CREATE TABLE good_table (id INTEGER PRIMARY KEY)"
	if err := applyMigration(db, "20261201_000000", goodSQL); err != nil {
		t.Fatalf("apply good migration: %v", err)
	}

	// Apply a bad migration — fails (table already exists).
	badSQL := "CREATE TABLE good_table (id INTEGER)" // duplicate
	if err := applyMigration(db, "20261202_000000", badSQL); err == nil {
		t.Fatal("expected error from bad migration, got nil")
	}

	// Good version IS recorded.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = '20261201_000000'").Scan(&count); err != nil {
		t.Fatalf("check good version: %v", err)
	}
	if count != 1 {
		t.Errorf("expected good version recorded, got count=%d", count)
	}

	// Bad version is NOT recorded.
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = '20261202_000000'").Scan(&count); err != nil {
		t.Fatalf("check bad version: %v", err)
	}
	if count != 0 {
		t.Errorf("expected bad version not recorded, got count=%d", count)
	}
}

func TestMigrate_MultipleMigrations(t *testing.T) {
	// Apply two migrations directly and verify both versions are recorded.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// First migration.
	if err := applyMigration(db, "20261205_000000", "CREATE TABLE test_a (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("apply first migration: %v", err)
	}

	// Second migration.
	if err := applyMigration(db, "20261206_000000", "CREATE TABLE test_b (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("apply second migration: %v", err)
	}

	// Both versions recorded.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 migrations, got %d", count)
	}

	// Highest version is the second one.
	v, err := Version(db)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if v != "20261206_000000" {
		t.Errorf("expected version 20261206_000000, got %s", v)
	}

	// Both tables exist.
	for _, name := range []string{"test_a", "test_b"} {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
			t.Fatalf("check table %s: %v", name, err)
		}
		if n != 1 {
			t.Errorf("table %s: expected 1, got %d", name, n)
		}
	}
}

func TestMigrate_VersionQuery(t *testing.T) {
	// Fresh open: Version() returns the initial migration version.
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	v, err := Version(db)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if v != "20261205_000000" {
		t.Errorf("expected 20261205_000000, got %s", v)
	}

	// Fresh :memory: DB with no migrations applied: Version() returns "".
	db2, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db2.Close()

	if err := ensureSchemaMigrationsTable(db2); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	v2, err := Version(db2)
	if err != nil {
		t.Fatalf("Version empty: %v", err)
	}
	if v2 != "" {
		t.Errorf("expected empty version, got %s", v2)
	}
}
