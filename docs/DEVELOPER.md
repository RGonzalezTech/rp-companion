# Developer Setup

## Prerequisites

- **Go 1.26+** — [go.dev/dl](https://go.dev/dl/)
- **Node.js 20+** — [nodejs.org](https://nodejs.org/)
- **Wails v3 CLI** — `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- **govulncheck** — `go install golang.org/x/vuln/cmd/govulncheck@latest`

## Clone

```bash
git clone https://github.com/RGonzalezTech/rp-companion
cd rp-companion
```

## Install Dependencies

```bash
go mod download
cd frontend && npm install && cd ..
```

## Run in Dev Mode

```bash
wails3 dev
```

Hot-reloads the React frontend and regenerates TypeScript bindings on source changes.

## Build

```bash
# Native Windows build
wails3 build

# Headless build (no UI, for CI/testing)
wails3 build -tags server
```

## Run Tests

```bash
# Go unit tests
go test ./internal/...

# Database migration tests
go test ./internal/core/db/...

# Verify migration CLI compiles
go build ./cmd/migrate-gen/...

# Frontend tests
cd frontend && npm test && cd ..

# E2E tests (requires Playwright)
wails3 task test:e2e
```

## Full Verification Gate

```bash
wails3 task verify
```

Runs Go tests + vet + govulncheck + TypeScript binding check + frontend tests.
All must pass before pushing.

## Regenerate TypeScript Bindings

After changing any Go struct exported to TypeScript (in `internal/bridge/dto.go`):

```bash
wails3 generate bindings -ts -i -clean
```

**Never** hand-edit files inside `frontend/bindings/` — they are regenerated artifacts.

## Architecture

```
frontend/src/features/*  ──▶  frontend/bindings/* (generated)
                                      │
                                      ▼
                             internal/bridge/*  (Wails v3 services + DTOs)
                                      │
                         ┌────────────┴────────────┐
                         ▼                         ▼
                internal/core/*           internal/platform/*
               (pure Go, 0 Wails)        (OS adapters + stubs)
```

Read [docs/agents/ARCHITECTURE.md](agents/ARCHITECTURE.md) for the full layer rules and write-ownership boundaries.

- **`internal/core/`** — Pure Go business logic. No Wails imports. Testable offline.
  - **`internal/core/db/`** — SQLite database layer: connection management, timestamp-versioned migration engine, embedded SQL migration files.
- **`internal/bridge/`** — Thin Wails service layer. Exposes core as typed RPC.
- **`internal/platform/`** — OS-specific code (tray, paths, windows). Stubs for Linux/server builds.
- **`frontend/`** — React TypeScript UI.
- **`cmd/migrate-gen/`** — CLI tool for generating timestamped migration stubs.

## Database Migrations

Schema changes go through timestamp-versioned SQL migration files. Never hand-edit existing migration files or add tables inline.

1. Generate a new migration stub:
   ```bash
   go run ./cmd/migrate-gen "add foo table"
   ```
2. Write your DDL in the generated file under `internal/core/db/migrations/`.
3. Migrations run transactionally in timestamp order on every `db.Open()`.
4. The `schema_migrations` table tracks which migrations have been applied.
5. Pre-versioned databases (from before the migration engine was introduced) are bootstrapped automatically — the initial schema migration runs only if the DB doesn't already have it.

Existing caller code is unchanged: `db.Open(path)` works the same way.

## Commit Conventions

| Prefix  | Use for                             |
|---------|-------------------------------------|
| `feat:` | New features                        |
| `fix:`  | Bug fixes                           |
| `docs:` | Documentation only                  |
| `test:` | Test-only changes                   |
| `chore:`| Build, tooling, dependency updates  |

## Branch Naming

- `feature/<name>` — new features
- `fix/<name>` — bug fixes
- `docs/<name>` — documentation changes

## Contract-First Rule

DTO changes must always be followed by binding regeneration:

1. Edit `internal/bridge/dto.go`
2. Run `wails3 generate bindings -ts -i -clean`
3. Commit both the Go change AND the regenerated bindings
