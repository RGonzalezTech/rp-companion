# ADR-001: SQLite via modernc.org/sqlite

**Date:** 2025-12-05
**Status:** Accepted

## Context

RP Companion needs persistent local storage for characters, voice examples, quick phrases, and translation history. The storage must work in portable mode (single folder on a USB drive), impose near-zero deployment complexity, and require no separate server process or CGO dependency for cross-compilation.

Alternatives considered: BoltDB (pure-Go key-value store), JSON files, PostgreSQL.

## Decision

**Use SQLite via `modernc.org/sqlite`** — a pure-Go SQLite driver with zero CGO dependencies.

### Why not BoltDB?
BoltDB is a key-value store, not a relational database. Our data model has foreign-key relationships (voice examples → characters, quick phrases → characters, history → characters). BoltDB would require hand-rolled join logic and manual cascade-delete — SQL gives us `FOREIGN KEY ... ON DELETE CASCADE` for free.

### Why not JSON files?
JSON files don't scale past trivial data. Atomic writes, concurrent access, schema migrations, and rich queries all require custom code. SQLite handles all of these with a proven, 20-year-old engine.

### Why not PostgreSQL?
A separate server process violates the "single-file, zero-config" requirement for a portable desktop app. Users shouldn't need to install or manage a database server.

## Consequences

- **Positive:** Single `.db` file — trivially portable, back up, or delete
- **Positive:** Full SQL with foreign keys, indices, and cascading deletes
- **Positive:** `modernc.org/sqlite` is a pure-Go translation of SQLite's C code — no CGO, cross-compiles anywhere
- **Positive:** Schema migrations are straightforward with `CREATE TABLE IF NOT EXISTS`
- **Negative:** SQLite's write concurrency is limited (single writer). Acceptable for a single-user desktop app
- **Negative:** `modernc.org/sqlite` has a larger binary size than CGO SQLite (~3MB). Acceptable tradeoff for zero-CGO simplicity
