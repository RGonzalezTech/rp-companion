package db

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// --------------------------------------------------------------------------
// Open — file-based path
// --------------------------------------------------------------------------

func TestOpen_FileBasedCreatesParentDir(t *testing.T) {
	dir := t.TempDir()
	// Use a nested path so os.MkdirAll is exercised.
	path := dir + "/nested/sub/test.db"

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	// Verify tables exist after opening a file-based DB.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='characters'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("characters table: err=%v count=%d", err, count)
	}
}

// --------------------------------------------------------------------------
// bootstrapExisting — already-bootstrapped path (count > 0)
// --------------------------------------------------------------------------

func TestBootstrapExisting_AlreadyBootstrapped(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Insert a version row so count > 0.
	if _, err := db.Exec("INSERT INTO schema_migrations (version) VALUES ('20261205_000000')"); err != nil {
		t.Fatalf("insert version: %v", err)
	}

	// Should return nil immediately because count > 0.
	if err := bootstrapExisting(db, "20261205_000000"); err != nil {
		t.Fatalf("bootstrapExisting: %v", err)
	}
}

// --------------------------------------------------------------------------
// bootstrapExisting — fresh DB with no known tables (n == 0)
// --------------------------------------------------------------------------

func TestBootstrapExisting_FreshNoTables(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// No known application tables exist → should return nil
	// (lets the normal migration path handle it).
	if err := bootstrapExisting(db, "20261205_000000"); err != nil {
		t.Fatalf("bootstrapExisting: %v", err)
	}
}

// --------------------------------------------------------------------------
// bootstrapExisting — error checking known tables (query on closed DB)
// --------------------------------------------------------------------------

func TestBootstrapExisting_ClosedDB_CheckTables(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}
	db.Close()

	// bootstrapExisting queries sqlite_master for known tables → should fail.
	err = bootstrapExisting(db, "20261205_000000")
	if err == nil {
		t.Fatal("expected error from bootstrapExisting on closed DB, got nil")
	}
}

// --------------------------------------------------------------------------
// bootstrapExisting — error when inserting initial version (closed DB)
// --------------------------------------------------------------------------

func TestBootstrapExisting_ClosedDB_InsertVersion(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Manually create the 4 known tables so bootstrapExisting
	// proceeds to the INSERT path.
	schema := `
	CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT);
	CREATE TABLE voice_examples (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE quick_phrases (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE translations (id INTEGER PRIMARY KEY, character_id INTEGER);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create tables: %v", err)
	}

	db.Close()

	// Now bootstrapExisting will try to INSERT and fail.
	err = bootstrapExisting(db, "20261205_000000")
	if err == nil {
		t.Fatal("expected error from bootstrapExisting insert on closed DB, got nil")
	}
}

// --------------------------------------------------------------------------
// appliedVersions — error when table doesn't exist
// --------------------------------------------------------------------------

func TestAppliedVersions_NoSchemaMigrationsTable(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	// schema_migrations does not exist → appliedVersions should error.
	_, err = appliedVersions(db)
	if err == nil {
		t.Fatal("expected error from appliedVersions without schema_migrations, got nil")
	}
}

// --------------------------------------------------------------------------
// applyMigration — Begin error (closed DB)
// --------------------------------------------------------------------------

func TestApplyMigration_BeginError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}
	db.Close()

	err = applyMigration(db, "20261206_000000", "CREATE TABLE foo (id INTEGER PRIMARY KEY)")
	if err == nil {
		t.Fatal("expected error from applyMigration on closed DB, got nil")
	}
}

// --------------------------------------------------------------------------
// Version — error on closed DB
// --------------------------------------------------------------------------

func TestVersion_ClosedDB(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.Close()

	_, err = Version(db)
	if err == nil {
		t.Fatal("expected error from Version on closed DB, got nil")
	}
}

// --------------------------------------------------------------------------
// appliedVersions — successful case with no rows (empty table)
// --------------------------------------------------------------------------

func TestAppliedVersions_Empty(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	versions, err := appliedVersions(db)
	if err != nil {
		t.Fatalf("appliedVersions: %v", err)
	}
	if len(versions) != 0 {
		t.Errorf("expected 0 versions, got %d", len(versions))
	}
}

// --------------------------------------------------------------------------
// applyMigration — exec error (invalid SQL)
// --------------------------------------------------------------------------

func TestApplyMigration_ExecError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Invalid SQL should cause tx.Exec to fail.
	err = applyMigration(db, "20261206_000000", "BOGUS SQL STATEMENT")
	if err == nil {
		t.Fatal("expected error from invalid SQL, got nil")
	}
}

// --------------------------------------------------------------------------
// migrate — bootstrapExisting error path (trigger prevents INSERT)
// --------------------------------------------------------------------------

func TestMigrate_BootstrapError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Create all 4 known tables so bootstrapExisting tries to INSERT.
	schema := `
	CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT);
	CREATE TABLE voice_examples (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE quick_phrases (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE translations (id INTEGER PRIMARY KEY, character_id INTEGER);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create tables: %v", err)
	}

	// Trigger that prevents INSERT on schema_migrations.
	if _, err := db.Exec(`CREATE TRIGGER prevent_insert BEFORE INSERT ON schema_migrations
		BEGIN SELECT RAISE(ABORT, 'test: insert blocked'); END`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	// migrate calls bootstrapExisting → INSERT fails → error propagated.
	err = migrate(db)
	if err == nil {
		t.Fatal("expected error from migrate (bootstrapExisting insert blocked), got nil")
	}
}

// --------------------------------------------------------------------------
// migrate — appliedVersions error path (corrupt schema_migrations)
// --------------------------------------------------------------------------

func TestMigrate_AppliedVersionsError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	// Drop the table ensureSchemaMigrationsTable would create and replace it
	// with a version that lacks the "version" column so appliedVersions fails.
	if _, err := db.Exec("CREATE TABLE schema_migrations (dummy INTEGER)"); err != nil {
		t.Fatalf("create corrupt table: %v", err)
	}

	// Pre-seed a row so bootstrapExisting sees count > 0 and returns nil.
	if _, err := db.Exec("INSERT INTO schema_migrations (dummy) VALUES (1)"); err != nil {
		t.Fatalf("seed row: %v", err)
	}

	// migrate: ensureSchemaMigrationsTable is a no-op (table exists).
	// bootstrapExisting: count > 0 → returns nil.
	// appliedVersions: SELECT version FROM schema_migrations → column missing → error.
	err = migrate(db)
	if err == nil {
		t.Fatal("expected error from migrate (appliedVersions missing column), got nil")
	}
}

// --------------------------------------------------------------------------
// migrate — applyMigration error path (trigger prevents version INSERT)
// --------------------------------------------------------------------------

func TestMigrate_ApplyMigrationError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Trigger prevents INSERT on schema_migrations.
	// Migration SQL will succeed (creating tables), but version INSERT fails.
	if _, err := db.Exec(`CREATE TRIGGER prevent_insert BEFORE INSERT ON schema_migrations
		BEGIN SELECT RAISE(ABORT, 'test: insert blocked'); END`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	err = migrate(db)
	if err == nil {
		t.Fatal("expected error from migrate (applyMigration insert blocked), got nil")
	}
}

// --------------------------------------------------------------------------
// bootstrapExisting — INSERT error via trigger
// --------------------------------------------------------------------------

func TestBootstrapExisting_InsertError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Create all 4 known tables so INSERT path is reached.
	schema := `
	CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT);
	CREATE TABLE voice_examples (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE quick_phrases (id INTEGER PRIMARY KEY, character_id INTEGER);
	CREATE TABLE translations (id INTEGER PRIMARY KEY, character_id INTEGER);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create tables: %v", err)
	}

	// Trigger prevents INSERT.
	if _, err := db.Exec(`CREATE TRIGGER prevent_insert BEFORE INSERT ON schema_migrations
		BEGIN SELECT RAISE(ABORT, 'test: insert blocked'); END`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	err = bootstrapExisting(db, "20261205_000000")
	if err == nil {
		t.Fatal("expected error from bootstrapExisting (insert blocked), got nil")
	}
}

// --------------------------------------------------------------------------
// applyMigration — INSERT version error via trigger
// --------------------------------------------------------------------------

func TestApplyMigration_InsertVersionError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := ensureSchemaMigrationsTable(db); err != nil {
		t.Fatalf("ensureSchemaMigrationsTable: %v", err)
	}

	// Trigger prevents INSERT on schema_migrations.
	if _, err := db.Exec(`CREATE TRIGGER prevent_insert BEFORE INSERT ON schema_migrations
		BEGIN SELECT RAISE(ABORT, 'test: insert blocked'); END`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	// applyMigration execs valid SQL, but INSERT version will fail.
	err = applyMigration(db, "20261206_000000", "CREATE TABLE foo (id INTEGER PRIMARY KEY)")
	if err == nil {
		t.Fatal("expected error from applyMigration (insert blocked), got nil")
	}

	// Verify the table was NOT created (rolled back).
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='foo'").Scan(&count); err != nil {
		t.Fatalf("check foo: %v", err)
	}
	if count != 0 {
		t.Errorf("expected foo table not to exist (rolled back), got count=%d", count)
	}
}

// --------------------------------------------------------------------------
// ensureSchemaMigrationsTable — error on closed DB
// --------------------------------------------------------------------------

func TestEnsureSchemaMigrationsTable_ClosedDB(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.Close()

	err = ensureSchemaMigrationsTable(db)
	if err == nil {
		t.Fatal("expected error from ensureSchemaMigrationsTable on closed DB, got nil")
	}
}
