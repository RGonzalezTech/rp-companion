package db

import (
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type migration struct {
	version string
	name    string
	sql     string
}

// sortedMigrations reads embedded SQL migration files, parses the timestamp
// prefix from each filename (YYYYMMDD_HHMMSS_description.sql), and returns
// them sorted by version string. It panics on duplicate timestamps.
func sortedMigrations() []migration {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		panic(fmt.Errorf("read migrations dir: %w", err))
	}

	var migs []migration
	seen := make(map[string]bool)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		// Parse timestamp prefix: YYYYMMDD_HHMMSS_description.sql
		parts := strings.SplitN(name, "_", 3)
		if len(parts) < 3 {
			panic(fmt.Errorf("migration filename missing timestamp prefix: %s", name))
		}
		version := parts[0] + "_" + parts[1]

		if seen[version] {
			panic(fmt.Errorf("duplicate migration version: %s", version))
		}
		seen[version] = true

		content, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			panic(fmt.Errorf("read migration file %s: %w", name, err))
		}

		migs = append(migs, migration{
			version: version,
			name:    name,
			sql:     string(content),
		})
	}

	sort.Slice(migs, func(i, j int) bool {
		return migs[i].version < migs[j].version
	})

	return migs
}

// ensureSchemaMigrationsTable creates the version-tracking table if it does
// not already exist.
func ensureSchemaMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT NOT NULL PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	return nil
}

// bootstrapExisting seeds the initial version for databases that already have
// the four known tables but no schema_migrations rows (pre-versioned DBs).
func bootstrapExisting(db *sql.DB, firstVersion string) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		return fmt.Errorf("check schema_migrations: %w", err)
	}
	if count > 0 {
		return nil // already bootstrapped
	}

	// Check if the 4 known tables from the initial schema exist.
	known := []string{"characters", "voice_examples", "quick_phrases", "translations"}
	for _, name := range known {
		var n int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			name,
		).Scan(&n); err != nil {
			return fmt.Errorf("check table %s: %w", name, err)
		}
		if n == 0 {
			return nil // fresh database, let normal migration handle it
		}
	}

	// All 4 tables exist — seed the initial version.
	_, err := db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", firstVersion)
	if err != nil {
		return fmt.Errorf("bootstrap initial version: %w", err)
	}
	return nil
}

// appliedVersions returns a set of version strings already recorded in
// schema_migrations.
func appliedVersions(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("query applied versions: %w", err)
	}
	defer rows.Close()

	versions := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan version: %w", err)
		}
		versions[v] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate versions: %w", err)
	}
	return versions, nil
}

// applyMigration wraps a single migration in a transaction: BEGIN, execute
// the SQL, record the version, COMMIT. On any error the transaction is
// rolled back and the version is not recorded.
func applyMigration(db *sql.DB, version string, sqlContent string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // no-op after successful Commit

	if _, err := tx.Exec(sqlContent); err != nil {
		return fmt.Errorf("exec migration SQL: %w", err)
	}

	if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
		return fmt.Errorf("record version: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// migrate ensures the schema_migrations table exists, bootstraps any
// pre-versioned database, and applies all outstanding migrations in order.
func migrate(db *sql.DB) error {
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return err
	}

	migrations := sortedMigrations()
	if len(migrations) > 0 {
		if err := bootstrapExisting(db, migrations[0].version); err != nil {
			return err
		}
	}

	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}

		if err := applyMigration(db, m.version, m.sql); err != nil {
			return fmt.Errorf("migration %s (%s): %w", m.version, m.name, err)
		}
	}

	return nil
}

// Version returns the highest applied migration version, or "" if none.
func Version(db *sql.DB) (string, error) {
	var v string
	err := db.QueryRow("SELECT COALESCE(MAX(version), '') FROM schema_migrations").Scan(&v)
	if err != nil {
		return "", fmt.Errorf("query max version: %w", err)
	}
	return v, nil
}
