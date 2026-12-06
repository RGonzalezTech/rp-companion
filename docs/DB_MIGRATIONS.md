# Database Migrations

RP Companion uses a timestamp-versioned migration engine for SQLite schema
changes. Migrations are pure SQL files embedded at build time and applied
transactionally on every `db.Open()`.

## How Migrations Work

- **Where:** `internal/core/db/migrations/`
- **Naming:** `<YYYYMMDD_HHMMSS>_<description>.sql` (e.g. `20261205_143052_add_last_used.sql`)
- **Ordering:** Timestamp-prefixed, applied in lexicographic order
- **Tracking:** The `schema_migrations` table records every applied version
- **Transaction:** Each migration runs in its own `BEGIN/COMMIT` — all-or-nothing per file
- **Forward-only:** No rollbacks. Add new migrations to evolve the schema forward

`db.Open(path)` runs any unapplied migrations automatically. Callers are
unaffected — the signature has not changed.

## Creating a New Migration

```bash
# Generate a timestamped stub file
go run ./cmd/migrate-gen "add last_used_at to characters"
```

This creates `internal/core/db/migrations/20261205_143052_add_last_used_at_to_characters.sql`
with a header comment. Write your DDL in that file:

```sql
-- Migration: add last_used_at to characters
ALTER TABLE characters ADD COLUMN last_used_at TEXT NOT NULL DEFAULT '';
```

## Bootstrap (Pre-Versioned Databases)

Databases created before the migration engine was introduced (before PR #13)
already have the 4 core tables but no `schema_migrations` table. On first
open, the engine detects this and records the initial schema migration as
already applied — no data is touched, no `CREATE TABLE` is re-run.

## Rules

- **Never reorder, rename, or delete a committed migration file.** The
  `schema_migrations` table references them by timestamp. Removing one
  causes the engine to re-apply a migration that already ran (which will
  fail on existing tables/columns).
- **Only add new migration files.** Timeline goes forward.
- **Use `migrate-gen`, don't hand-name files.** The timestamp format must
  match `YYYYMMDD_HHMMSS` or the migration is ignored.
- **No `IF NOT EXISTS` in migration SQL** (except the initial bootstrap
  migration). Migrations should fail loudly if they can't apply — a
  silent no-op hides real problems.

## WAL Journal Mode

`PRAGMA journal_mode=WAL` is enabled on every `db.Open()`, immediately
after `PRAGMA foreign_keys = ON`. WAL allows concurrent reads during writes
and is safer for desktop apps that may be killed unexpectedly.

## Testing Migrations

```bash
# All db package tests (migration engine + schema)
go test ./internal/core/db/...

# Verify the CLI compiles
go build ./cmd/migrate-gen/...

# Full verification gate (includes everything above)
wails3 task verify
```

## Troubleshooting

If a migration fails, the app logs contain the error (look for `"migrate:"`
prefix). The transaction rolls back and no version is recorded, so the
migration retries on the next `db.Open()`. Fix the SQL file and restart.

If the `schema_migrations` table is corrupted, delete `data.db` and restart
— the engine creates a fresh database with all migrations applied.
